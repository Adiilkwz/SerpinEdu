package usecase

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/course/internal/domain"
)

// Covers uploads and replaces the cover images of courses (FR-AUT-02, ADR-0011).
type Covers struct {
	tx      Transactor
	courses Repository
	covers  CoverRepository
	files   FileStorage
	logger  *slog.Logger
}

// NewCovers creates the use case.
func NewCovers(tx Transactor, courses Repository, covers CoverRepository, files FileStorage, logger *slog.Logger) *Covers {
	return &Covers{tx: tx, courses: courses, covers: covers, files: files, logger: logger}
}

// Upload stores a new cover of an own draft or rejected course and returns its object key.
//
// The file gets a new random key on every upload, so browsers never show an old cached
// image. The file is uploaded before the course row is locked, so a slow upload does not
// hold the lock; the access is checked again under the lock. The previous cover is deleted
// after the new key is saved.
func (c *Covers) Upload(ctx context.Context, authorID, courseID string, data []byte) (string, error) {
	contentType, ext, err := domain.CheckCover(data)
	if err != nil {
		return "", err
	}
	if err := c.checkAccess(ctx, authorID, courseID); err != nil {
		return "", err
	}

	key, err := newCoverKey(ext)
	if err != nil {
		return "", err
	}
	if err := c.files.Put(ctx, key, contentType, bytes.NewReader(data), int64(len(data))); err != nil {
		return "", fmt.Errorf("upload cover: %w", err)
	}

	var previous string
	err = c.tx.WithinTx(ctx, func(ctx context.Context) error {
		h, err := c.courses.LockCourse(ctx, courseID)
		if err != nil {
			return err
		}
		if err := h.CheckAuthorAccess(authorID, true); err != nil {
			return err
		}
		previous, err = c.covers.SetCover(ctx, courseID, key)
		return err
	})
	if err != nil {
		c.deleteFile(ctx, key, "the new cover was not saved")
		return "", err
	}
	if previous != "" && previous != key {
		c.deleteFile(ctx, previous, "the cover was replaced")
	}
	return key, nil
}

func (c *Covers) checkAccess(ctx context.Context, authorID, courseID string) error {
	return c.tx.WithinTx(ctx, func(ctx context.Context) error {
		h, err := c.courses.LockCourse(ctx, courseID)
		if err != nil {
			return err
		}
		return h.CheckAuthorAccess(authorID, true)
	})
}

// deleteFile removes a file that is no longer used. A failure leaves an unused object in
// the storage but does not fail the request, so it is only logged.
func (c *Covers) deleteFile(ctx context.Context, key, reason string) {
	if err := c.files.Delete(context.WithoutCancel(ctx), key); err != nil {
		c.logger.Warn("could not delete an unused cover", "key", key, "reason", reason, "error", err)
	}
}

// newCoverKey returns a random object key under domain.CoverPrefix.
func newCoverKey(ext string) (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("cover key: %w", err)
	}
	return domain.CoverPrefix + hex.EncodeToString(b) + ext, nil
}
