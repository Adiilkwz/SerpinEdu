package usecase

import (
	"reflect"
	"testing"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/course/internal/domain"
)

func TestFRLRN03_NeighboursCrossModuleBorders(t *testing.T) {
	course := domain.Course{
		CourseHeader: domain.CourseHeader{ID: "c", AuthorID: "a", Status: domain.StatusPublished},
		Modules: []domain.Module{
			{ID: "m1", Lessons: []domain.Lesson{{ID: "l1", Title: "One"}, {ID: "l2", Title: "Two"}}},
			{ID: "m2", Lessons: []domain.Lesson{}},
			{ID: "m3", Lessons: []domain.Lesson{{ID: "l3", Title: "Three"}}},
		},
	}
	tests := map[string]struct {
		prev, next *LessonRef
		module     string
	}{
		"l1": {nil, &LessonRef{"l2", "Two"}, "m1"},
		"l2": {&LessonRef{"l1", "One"}, &LessonRef{"l3", "Three"}, "m1"},
		"l3": {&LessonRef{"l2", "Two"}, nil, "m3"},
	}
	for id, want := range tests {
		got, err := lessonContext(course, id)
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		if !reflect.DeepEqual(got.Previous, want.prev) || !reflect.DeepEqual(got.Next, want.next) || got.ModuleID != want.module {
			t.Errorf("%s: previous %v, next %v, module %s; want %v, %v, %s",
				id, got.Previous, got.Next, got.ModuleID, want.prev, want.next, want.module)
		}
		if !reflect.DeepEqual(got.LessonIDs, []string{"l1", "l2", "l3"}) || got.CourseID != "c" || got.AuthorID != "a" {
			t.Errorf("%s: %+v", id, got)
		}
	}
	if _, err := lessonContext(course, "missing"); err != domain.ErrNotFound {
		t.Errorf("missing lesson: got %v, want ErrNotFound", err)
	}
}
