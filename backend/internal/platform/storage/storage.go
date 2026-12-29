// Package storage stores files in the S3-compatible object storage (ADR-0005, ADR-0010):
// course covers now, lesson attachments and certificates later. It uses only the S3 API,
// so the storage server (RustFS in Docker Compose) can be replaced.
//
// Covers are public: the bucket policy lets anyone read the objects under PublicPrefix, so
// the catalog shows them to guests with a stable address (ADR-0011). Every other object is
// private and will be opened with temporary links after an access check.
package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/config"
)

// PublicPrefix is the folder of the bucket that anyone may read (ADR-0011).
const PublicPrefix = "covers/"

// Client uploads and deletes objects in one bucket.
type Client struct {
	s3        *s3.Client
	bucket    string
	publicURL string
}

// New creates a client. The storage is addressed by path (http://storage:9000/<bucket>/<key>),
// which RustFS and other single-server installations need.
func New(cfg config.S3) (*Client, error) {
	if _, err := httpURL(cfg.Endpoint); err != nil {
		return nil, fmt.Errorf("storage: S3_ENDPOINT: %w", err)
	}
	public, err := httpURL(cfg.PublicURL)
	if err != nil {
		return nil, fmt.Errorf("storage: S3_PUBLIC_URL: %w", err)
	}
	client := s3.New(s3.Options{
		Region:       cfg.Region,
		BaseEndpoint: aws.String(cfg.Endpoint),
		UsePathStyle: true,
		Credentials:  credentials.NewStaticCredentialsProvider(cfg.AccessKey, cfg.SecretKey, ""),
		// Checksums are sent only where the S3 API requires them; not every S3-compatible
		// server supports the newer checksum headers.
		RequestChecksumCalculation: aws.RequestChecksumCalculationWhenRequired,
		ResponseChecksumValidation: aws.ResponseChecksumValidationWhenRequired,
	})
	return &Client{
		s3:        client,
		bucket:    cfg.Bucket,
		publicURL: strings.TrimRight(public.String(), "/"),
	}, nil
}

// httpURL parses an http or https address with a host.
func httpURL(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, err
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("%q is not an http or https address", raw)
	}
	return u, nil
}

// EnsureBucket creates the bucket if it does not exist and sets its policy: public read of
// PublicPrefix only. It is called when the API starts (ADR-0010: the bucket is not created
// by Docker Compose) and may be called again.
func (c *Client) EnsureBucket(ctx context.Context) error {
	_, err := c.s3.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: aws.String(c.bucket)})
	if err != nil {
		var notFound *types.NotFound
		if !errors.As(err, &notFound) {
			return fmt.Errorf("storage: check bucket %s: %w", c.bucket, err)
		}
		_, err = c.s3.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: aws.String(c.bucket)})
		var owned *types.BucketAlreadyOwnedByYou
		if err != nil && !errors.As(err, &owned) {
			return fmt.Errorf("storage: create bucket %s: %w", c.bucket, err)
		}
	}
	_, err = c.s3.PutBucketPolicy(ctx, &s3.PutBucketPolicyInput{
		Bucket: aws.String(c.bucket),
		Policy: aws.String(publicReadPolicy(c.bucket)),
	})
	if err != nil {
		return fmt.Errorf("storage: set the policy of bucket %s: %w", c.bucket, err)
	}
	return nil
}

// publicReadPolicy lets anyone read the objects under PublicPrefix. Listing the bucket and
// reading other objects still need the access key.
func publicReadPolicy(bucket string) string {
	return `{"Version":"2012-10-17","Statement":[{"Sid":"PublicReadCovers","Effect":"Allow",` +
		`"Principal":{"AWS":["*"]},"Action":["s3:GetObject"],` +
		`"Resource":["arn:aws:s3:::` + bucket + `/` + PublicPrefix + `*"]}]}`
}

// Put uploads an object of the given size and content type.
func (c *Client) Put(ctx context.Context, key, contentType string, body io.Reader, size int64) error {
	_, err := c.s3.PutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(c.bucket),
		Key:           aws.String(key),
		Body:          body,
		ContentLength: aws.Int64(size),
		ContentType:   aws.String(contentType),
	})
	if err != nil {
		return fmt.Errorf("storage: put %s: %w", key, err)
	}
	return nil
}

// Delete removes an object. Removing an object that does not exist is not an error.
func (c *Client) Delete(ctx context.Context, key string) error {
	_, err := c.s3.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: aws.String(c.bucket), Key: aws.String(key)})
	if err != nil {
		return fmt.Errorf("storage: delete %s: %w", key, err)
	}
	return nil
}

// PublicURL returns the address at which the browser opens a public object, or "" for a key
// outside PublicPrefix, which is not readable without a temporary link.
func (c *Client) PublicURL(key string) string {
	if !strings.HasPrefix(key, PublicPrefix) {
		return ""
	}
	return c.publicURL + "/" + url.PathEscape(c.bucket) + "/" + escapeKey(key)
}

// escapeKey escapes each segment of an object key and keeps the slashes.
func escapeKey(key string) string {
	parts := strings.Split(key, "/")
	for i, p := range parts {
		parts[i] = url.PathEscape(p)
	}
	return strings.Join(parts, "/")
}
