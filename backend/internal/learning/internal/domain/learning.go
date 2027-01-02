// Package domain contains the rules of learning: who may open a lesson, which lessons can
// be marked as completed, and the course progress (FR-LRN-03, FR-LRN-05, FR-LRN-07). It
// imports only the standard library (ADR-0008).
package domain

import (
	"errors"
	"time"
)

// Roles and lesson types as the other modules name them.
const (
	RoleAdministrator = "administrator"
	LessonTest        = "test"
)

// Errors of the use cases. The HTTP adapter turns them into the error codes of the API.
var (
	ErrNotFound       = errors.New("lesson not found")
	ErrNotEnrolled    = errors.New("not enrolled")
	ErrNotCompletable = errors.New("lesson not completable")
)

// CanOpen reports whether a user may open a lesson of a course: a student enrolled in the
// course, the author of the course and an administrator may (scenario 8.5 of the
// architecture description).
func CanOpen(userID, role, courseAuthorID string, enrolled bool) bool {
	return enrolled || role == RoleAdministrator || userID == courseAuthorID
}

// CheckCompletable returns ErrNotCompletable for a test lesson: it is completed by passing
// the test (FR-AUT-05, added later). Video and text lessons are marked by the student.
func CheckCompletable(lessonType string) error {
	if lessonType == LessonTest {
		return ErrNotCompletable
	}
	return nil
}

// Progress is the progress of a student in a course: completed lessons out of all lessons,
// test lessons included (FR-LRN-07; decided on 20.12).
type Progress struct {
	Completed int
	Total     int
}

// Percent is the completed share as a whole percentage, rounded down, so 100 % means that
// every lesson is completed (199 of 200 is 99 %).
func (p Progress) Percent() int {
	if p.Total == 0 {
		return 0
	}
	return p.Completed * 100 / p.Total
}

// Gamification is what the completion of a lesson gave in XP, level, streak and
// achievements (FR-GAM-01, FR-GAM-04); the gamification module calculates it (DIP-39).
type Gamification struct {
	XPAwarded     int
	XPTotal       int
	Level         int
	NextLevelXP   int
	StreakCurrent int
	TodayCounted  bool
	Achievements  []Achievement
}

// Achievement is an achievement unlocked by the completion.
type Achievement struct {
	Code   string
	NameEN string
	NameRU string
}

// Completion is a recorded completion of a lesson.
type Completion struct {
	LessonID    string
	CompletedAt time.Time
	// First is false if the lesson was already completed: nothing new was recorded.
	First bool
}
