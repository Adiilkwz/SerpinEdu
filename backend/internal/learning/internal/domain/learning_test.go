package domain

import (
	"errors"
	"testing"
)

func TestFRLRN03_WhoMayOpenALesson(t *testing.T) {
	tests := []struct {
		name           string
		userID, role   string
		enrolled, want bool
	}{
		{"enrolled student", "s1", "student", true, true},
		{"student who is not enrolled", "s1", "student", false, false},
		{"author of the course", "a1", "author", false, true},
		{"another author", "a2", "author", false, false},
		{"administrator", "x1", "administrator", false, true},
	}
	for _, tc := range tests {
		if got := CanOpen(tc.userID, tc.role, "a1", tc.enrolled); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestFRLRN05_TestLessonIsNotMarkedByHand(t *testing.T) {
	if err := CheckCompletable("test"); !errors.Is(err, ErrNotCompletable) {
		t.Errorf("test: got %v, want ErrNotCompletable", err)
	}
	for _, lessonType := range []string{"video", "text"} {
		if err := CheckCompletable(lessonType); err != nil {
			t.Errorf("%s: got %v, want nil", lessonType, err)
		}
	}
}

func TestFRLRN07_PercentIsRoundedDown(t *testing.T) {
	tests := []struct {
		completed, total, want int
	}{
		{0, 16, 0}, {1, 16, 6}, {1, 3, 33}, {2, 3, 66}, {199, 200, 99}, {200, 200, 100}, {0, 0, 0},
	}
	for _, tc := range tests {
		if got := (Progress{tc.completed, tc.total}).Percent(); got != tc.want {
			t.Errorf("%d of %d: got %d %%, want %d %%", tc.completed, tc.total, got, tc.want)
		}
	}
}
