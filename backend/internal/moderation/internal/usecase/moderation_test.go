package usecase

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/moderation/internal/domain"
)

type fakeTx struct{ calls int }

func (f *fakeTx) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	f.calls++
	return fn(ctx)
}

type fakeCourses struct {
	pending  []QueueCourse
	applyErr error
	applied  []bool
}

func (f *fakeCourses) PendingReview(_ context.Context, _, _ int) ([]QueueCourse, int, error) {
	return f.pending, len(f.pending), nil
}

func (f *fakeCourses) ApplyDecision(_ context.Context, _ string, approve bool) (string, error) {
	if f.applyErr != nil {
		return "", f.applyErr
	}
	f.applied = append(f.applied, approve)
	if approve {
		return "published", nil
	}
	return "rejected", nil
}

type fakeUsers map[string]string

func (f fakeUsers) NamesByID(context.Context, []string) (map[string]string, error) { return f, nil }

type stored struct {
	courseID, administratorID, decision string
	comment                             *string
}

type fakeRepo struct{ decisions []stored }

var decidedAt = time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)

func (f *fakeRepo) InsertDecision(_ context.Context, courseID, administratorID, decision string, comment *string) (time.Time, error) {
	f.decisions = append(f.decisions, stored{courseID, administratorID, decision, comment})
	return decidedAt, nil
}

func (f *fakeRepo) LatestComment(context.Context, string) (string, error) { return "", nil }

func TestFRADM01_RejectionIsRecordedWithTheStatusChange(t *testing.T) {
	tx, courses, repo := &fakeTx{}, &fakeCourses{}, &fakeRepo{}
	m := New(tx, courses, fakeUsers{}, repo)

	res, err := m.Decide(context.Background(), "admin-1", "course-1", domain.Decision{Comment: "Add a cover."})
	if err != nil {
		t.Fatalf("Decide: %v", err)
	}
	want := Result{CourseID: "course-1", Status: "rejected", Comment: "Add a cover.", DecidedAt: decidedAt}
	if res != want {
		t.Errorf("got %+v, want %+v", res, want)
	}
	if tx.calls != 1 || len(repo.decisions) != 1 || repo.decisions[0].decision != "rejected" ||
		*repo.decisions[0].comment != "Add a cover." || repo.decisions[0].administratorID != "admin-1" {
		t.Errorf("tx calls %d, decisions %+v", tx.calls, repo.decisions)
	}
}

func TestFRADM01_ApprovalWithoutCommentStoresNull(t *testing.T) {
	repo := &fakeRepo{}
	res, err := New(&fakeTx{}, &fakeCourses{}, fakeUsers{}, repo).
		Decide(context.Background(), "admin-1", "course-1", domain.Decision{Approve: true})
	if err != nil || res.Status != "published" || res.Comment != "" {
		t.Fatalf("got %+v, %v", res, err)
	}
	if repo.decisions[0].decision != "approved" || repo.decisions[0].comment != nil {
		t.Errorf("stored %+v, want approved with a NULL comment", repo.decisions[0])
	}
}

func TestFRADM01_NoDecisionIsRecordedIfTheCourseIsNotPending(t *testing.T) {
	repo := &fakeRepo{}
	courses := &fakeCourses{applyErr: domain.ErrNotPendingReview}
	_, err := New(&fakeTx{}, courses, fakeUsers{}, repo).
		Decide(context.Background(), "admin-1", "course-1", domain.Decision{Approve: true})
	if !errors.Is(err, domain.ErrNotPendingReview) || len(repo.decisions) != 0 {
		t.Errorf("err %v, decisions %v; want ErrNotPendingReview and nothing stored", err, repo.decisions)
	}
}

func TestFRADM01_QueueShowsTheAuthorNames(t *testing.T) {
	courses := &fakeCourses{pending: []QueueCourse{
		{ID: "c1", Title: "Go", AuthorID: "a1", Category: "programming"},
		{ID: "c2", Title: "SQL", AuthorID: "a2", Category: "data"},
	}}
	page, err := New(&fakeTx{}, courses, fakeUsers{"a1": "Adil", "a2": "Yerassyl"}, &fakeRepo{}).
		Queue(context.Background(), domain.Queue{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("Queue: %v", err)
	}
	want := QueuePage{Total: 2, Items: []QueueItem{
		{QueueCourse: courses.pending[0], AuthorName: "Adil"},
		{QueueCourse: courses.pending[1], AuthorName: "Yerassyl"},
	}}
	if !reflect.DeepEqual(page, want) {
		t.Errorf("got %+v, want %+v", page, want)
	}
}
