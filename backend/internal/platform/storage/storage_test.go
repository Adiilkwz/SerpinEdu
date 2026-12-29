package storage

import (
	"encoding/json"
	"testing"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/config"
)

func newClient(t *testing.T, publicURL string) *Client {
	t.Helper()
	c, err := New(config.S3{Endpoint: "http://storage:9000", PublicURL: publicURL, AccessKey: "a",
		SecretKey: "s", Bucket: "serpinedu-media", Region: "us-east-1"})
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	return c
}

func TestPublicURLUsesTheBrowserAddress(t *testing.T) {
	c := newClient(t, "http://localhost:9000/")
	got := c.PublicURL("covers/3f2a.png")
	if want := "http://localhost:9000/serpinedu-media/covers/3f2a.png"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestPrivateObjectsHaveNoPublicURL(t *testing.T) {
	c := newClient(t, "http://localhost:9000")
	for _, key := range []string{"attachments/a.pdf", "certificates/c.pdf", "coversX/a.png", ""} {
		if got := c.PublicURL(key); got != "" {
			t.Errorf("PublicURL(%q) = %q, want empty", key, got)
		}
	}
}

func TestPolicyAllowsOnlyReadingCovers(t *testing.T) {
	var p struct {
		Statement []struct {
			Effect   string
			Action   []string
			Resource []string
		}
	}
	if err := json.Unmarshal([]byte(publicReadPolicy("serpinedu-media")), &p); err != nil {
		t.Fatalf("policy is not JSON: %v", err)
	}
	if len(p.Statement) != 1 {
		t.Fatalf("statements %+v", p.Statement)
	}
	s := p.Statement[0]
	if s.Effect != "Allow" || len(s.Action) != 1 || s.Action[0] != "s3:GetObject" ||
		len(s.Resource) != 1 || s.Resource[0] != "arn:aws:s3:::serpinedu-media/covers/*" {
		t.Errorf("statement %+v", s)
	}
}

func TestNewRejectsAnInvalidAddress(t *testing.T) {
	if _, err := New(config.S3{Endpoint: "storage:9000", PublicURL: "http://localhost:9000"}); err == nil {
		t.Error("expected an error for an endpoint without a scheme")
	}
}
