package usecase

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/enrollment/internal/domain"
)

type fakeRepo struct {
	rows  []domain.Enrollment
	total int
	limit int
	skip  int
}

func (f *fakeRepo) Insert(context.Context, string, string) (domain.Enrollment, error) {
	return domain.Enrollment{}, nil
}
func (f *fakeRepo) CountStudents(context.Context, string) (int, error) { return 0, nil }
func (f *fakeRepo) ListByStudent(_ context.Context, _ string, limit, offset int) ([]domain.Enrollment, int, error) {
	f.limit, f.skip = limit, offset
	return f.rows, f.total, nil
}

type fakeCatalog map[string]domain.CourseCard

func (f fakeCatalog) CourseCards(_ context.Context, ids []string) (map[string]domain.CourseCard, error) {
	out := map[string]domain.CourseCard{}
	for _, id := range ids {
		if c, ok := f[id]; ok {
			out[id] = c
		}
	}
	return out, nil
}

type fakeProgress map[string]domain.Progress

func (f fakeProgress) CourseProgress(_ context.Context, _, courseID string) (domain.Progress, error) {
	return f[courseID], nil
}

func TestFRLRN12_MyEnrollments(t *testing.T) {
	at := time.Date(2027, 1, 2, 10, 0, 0, 0, time.UTC)
	repo := &fakeRepo{total: 7, rows: []domain.Enrollment{
		{CourseID: "b", EnrolledAt: at}, {CourseID: "hidden", EnrolledAt: at}, {CourseID: "a", EnrolledAt: at},
	}}
	catalog := fakeCatalog{"a": {ID: "a", Title: "A"}, "b": {ID: "b", Title: "B"}}
	progress := fakeProgress{"a": {Completed: 1, Total: 3, Percent: 33}}
	uc := New(nil, nil, repo, catalog, progress)

	page, err := uc.MyEnrollments(context.Background(), "s", 3, 3)
	if err != nil {
		t.Fatal(err)
	}
	if repo.limit != 3 || repo.skip != 6 {
		t.Errorf("limit %d offset %d, want 3 and 6", repo.limit, repo.skip)
	}
	var ids []string
	for _, it := range page.Items {
		ids = append(ids, it.Course.ID)
	}
	// The order of the repository is kept; a course that is not in the catalog is left out.
	if !reflect.DeepEqual(ids, []string{"b", "a"}) || page.Total != 7 || page.Page != 3 || page.PageSize != 3 {
		t.Errorf("page %+v", page)
	}
	if page.Items[1].Progress != progress["a"] {
		t.Errorf("progress %+v, want %+v", page.Items[1].Progress, progress["a"])
	}

	var outOfRange domain.ErrPageOutOfRange
	if _, err := uc.MyEnrollments(context.Background(), "s", 0, 20); !errors.As(err, &outOfRange) {
		t.Errorf("page 0: %v, want ErrPageOutOfRange", err)
	}
}
