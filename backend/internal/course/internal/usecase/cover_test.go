package usecase

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/course/internal/domain"
)

var png = []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1A, '\n', 1, 2, 3}

// fakeTx runs fn without a database.
type fakeTx struct{}

func (fakeTx) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error { return fn(ctx) }

// fakeCourses implements the part of Repository the cover use case calls.
type fakeCourses struct {
	Repository
	header   domain.CourseHeader
	cover    string
	setErr   error
	lockCall int
	// statusOnSecondLock changes the status between the two checks, as if the course were
	// submitted while the file was uploading.
	statusOnSecondLock string
}

func (f *fakeCourses) LockCourse(context.Context, string) (domain.CourseHeader, error) {
	f.lockCall++
	if f.lockCall == 2 && f.statusOnSecondLock != "" {
		f.header.Status = f.statusOnSecondLock
	}
	if f.header.ID == "" {
		return domain.CourseHeader{}, domain.ErrNotFound
	}
	return f.header, nil
}

func (f *fakeCourses) SetCover(_ context.Context, _, key string) (string, error) {
	if f.setErr != nil {
		return "", f.setErr
	}
	prev := f.cover
	f.cover = key
	return prev, nil
}

type fakeFiles struct {
	put     map[string]string // key → content type
	deleted []string
}

func (f *fakeFiles) Put(_ context.Context, key, contentType string, body io.Reader, _ int64) error {
	if f.put == nil {
		f.put = map[string]string{}
	}
	_, _ = io.ReadAll(body)
	f.put[key] = contentType
	return nil
}

func (f *fakeFiles) Delete(_ context.Context, key string) error {
	f.deleted = append(f.deleted, key)
	return nil
}

func newCovers(courses *fakeCourses, files *fakeFiles) *Covers {
	return NewCovers(fakeTx{}, courses, courses, files, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func draft() domain.CourseHeader {
	return domain.CourseHeader{ID: "c1", AuthorID: "a1", Status: domain.StatusDraft}
}

func TestFRAUT02_CoverGetsANewRandomKeyAndReplacesTheOldOne(t *testing.T) {
	courses := &fakeCourses{header: draft(), cover: "covers/old.png"}
	files := &fakeFiles{}
	key, err := newCovers(courses, files).Upload(context.Background(), "a1", "c1", png)
	if err != nil {
		t.Fatalf("upload: %v", err)
	}
	if !strings.HasPrefix(key, "covers/") || !strings.HasSuffix(key, ".png") || len(key) != len("covers/")+32+4 {
		t.Errorf("key %q", key)
	}
	if files.put[key] != "image/png" || courses.cover != key {
		t.Errorf("stored %v, course cover %q", files.put, courses.cover)
	}
	if len(files.deleted) != 1 || files.deleted[0] != "covers/old.png" {
		t.Errorf("deleted %v, want the old cover", files.deleted)
	}

	second, _ := newCovers(courses, files).Upload(context.Background(), "a1", "c1", png)
	if second == key {
		t.Error("two uploads got the same key")
	}
}

func TestFRAUT07_CoverOfAPendingCourseCannotChange(t *testing.T) {
	h := draft()
	h.Status = domain.StatusPendingReview
	files := &fakeFiles{}
	_, err := newCovers(&fakeCourses{header: h}, files).Upload(context.Background(), "a1", "c1", png)
	if !errors.Is(err, domain.ErrNotEditable) || len(files.put) != 0 {
		t.Errorf("err %v, uploaded %v; want ErrNotEditable and no upload", err, files.put)
	}
}

func TestNFRSEC03_CoverOfAnotherAuthorsCourseIsForbidden(t *testing.T) {
	files := &fakeFiles{}
	_, err := newCovers(&fakeCourses{header: draft()}, files).Upload(context.Background(), "a2", "c1", png)
	if !errors.Is(err, domain.ErrForbidden) || len(files.put) != 0 {
		t.Errorf("err %v, uploaded %v", err, files.put)
	}
}

func TestUploadedCoverIsDeletedWhenItCannotBeSaved(t *testing.T) {
	courses := &fakeCourses{header: draft(), statusOnSecondLock: domain.StatusPendingReview}
	files := &fakeFiles{}
	_, err := newCovers(courses, files).Upload(context.Background(), "a1", "c1", png)
	if !errors.Is(err, domain.ErrNotEditable) {
		t.Fatalf("err %v, want ErrNotEditable", err)
	}
	if len(files.put) != 1 || len(files.deleted) != 1 {
		t.Fatalf("put %v, deleted %v", files.put, files.deleted)
	}
	for key := range files.put {
		if files.deleted[0] != key {
			t.Errorf("deleted %v, want the new file %s", files.deleted, key)
		}
	}
}

func TestCoverFileIsCheckedBeforeTheCourse(t *testing.T) {
	_, err := newCovers(&fakeCourses{}, &fakeFiles{}).Upload(context.Background(), "a1", "c1", []byte("GIF89a"))
	if !errors.Is(err, domain.ErrUnsupportedMedia) {
		t.Errorf("err %v, want ErrUnsupportedMedia", err)
	}
}
