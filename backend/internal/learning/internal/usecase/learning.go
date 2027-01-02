// Package usecase contains the use cases of learning and the ports they need (ADR-0008).
package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/learning/internal/domain"
)

// Transactor runs work in one transaction (platform/database, ADR-0008 rule 4).
type Transactor interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// LessonRef names a lesson next to another one.
type LessonRef struct {
	ID    string
	Title string
}

// LessonInfo is a lesson with its course as the course module reports it.
type LessonInfo struct {
	ID          string
	ModuleID    string
	CourseID    string
	AuthorID    string
	Title       string
	Type        string
	VideoURL    *string
	TextContent *string
	Previous    *LessonRef
	Next        *LessonRef
	// LessonIDs are all lessons of the course in their order.
	LessonIDs []string
}

// Courses is the part of the course module that learning uses.
type Courses interface {
	// LessonContext returns a lesson with its course; an unknown lesson gives
	// domain.ErrNotFound.
	LessonContext(ctx context.Context, lessonID string) (LessonInfo, error)
}

// Enrollments tells whether a user is enrolled in a course (module enrollment).
type Enrollments interface {
	IsEnrolled(ctx context.Context, userID, courseID string) (bool, error)
}

// Gamification awards XP, level, streak and achievements for a completed lesson inside the
// transaction of the context (module gamification, DIP-39). first is false for a lesson
// that was already completed; then nothing is awarded (FR-GAM-02, NFR-REL-02).
type Gamification interface {
	LessonCompleted(ctx context.Context, studentID, lessonID string, first bool, at time.Time) (domain.Gamification, error)
}

// Repository stores lesson completions (table lesson_completions).
type Repository interface {
	// Complete records the completion; a lesson completed before keeps its first time and
	// gives First false.
	Complete(ctx context.Context, studentID, lessonID string) (domain.Completion, error)
	// IsCompleted reports whether the student has completed the lesson.
	IsCompleted(ctx context.Context, studentID, lessonID string) (bool, error)
	// CountCompleted returns how many of the lessons the student has completed.
	CountCompleted(ctx context.Context, studentID string, lessonIDs []string) (int, error)
}

// Lesson is a lesson as the student sees it.
type Lesson struct {
	LessonInfo
	Completed bool
}

// CompletionResult is the answer to a completion (LessonCompletion in the contract).
type CompletionResult struct {
	domain.Completion
	Progress     domain.Progress
	Gamification domain.Gamification
}

// Learning runs the use cases of students. The role check is done by the router
// (NFR-SEC-03), the check of enrolment here.
type Learning struct {
	tx           Transactor
	courses      Courses
	enrollments  Enrollments
	repo         Repository
	gamification Gamification // nil until the gamification module exists (DIP-39)
}

// New creates the use cases. gamification may be nil.
func New(tx Transactor, courses Courses, enrollments Enrollments, repo Repository, gamification Gamification) *Learning {
	return &Learning{tx: tx, courses: courses, enrollments: enrollments, repo: repo, gamification: gamification}
}

// Lesson returns a lesson to a student enrolled in its course, to the author of the course
// or to an administrator (FR-LRN-03); anyone else gets domain.ErrNotEnrolled.
func (l *Learning) Lesson(ctx context.Context, userID, role, lessonID string) (Lesson, error) {
	info, err := l.courses.LessonContext(ctx, lessonID)
	if err != nil {
		return Lesson{}, err
	}
	enrolled, err := l.enrollments.IsEnrolled(ctx, userID, info.CourseID)
	if err != nil {
		return Lesson{}, fmt.Errorf("check enrollment: %w", err)
	}
	if !domain.CanOpen(userID, role, info.AuthorID, enrolled) {
		return Lesson{}, domain.ErrNotEnrolled
	}
	out := Lesson{LessonInfo: info}
	if out.Completed, err = l.repo.IsCompleted(ctx, userID, lessonID); err != nil {
		return Lesson{}, fmt.Errorf("check completion: %w", err)
	}
	return out, nil
}

// Complete marks a video or text lesson as completed by an enrolled student, recalculates
// the course progress and awards gamification, all in one transaction (FR-LRN-05,
// FR-LRN-07, NFR-REL-01; architecture section 8.1). Completing it again records nothing
// new and still succeeds.
func (l *Learning) Complete(ctx context.Context, studentID, lessonID string) (CompletionResult, error) {
	info, err := l.courses.LessonContext(ctx, lessonID)
	if err != nil {
		return CompletionResult{}, err
	}
	var res CompletionResult
	err = l.tx.WithinTx(ctx, func(ctx context.Context) error {
		enrolled, err := l.enrollments.IsEnrolled(ctx, studentID, info.CourseID)
		if err != nil {
			return fmt.Errorf("check enrollment: %w", err)
		}
		if !enrolled {
			return domain.ErrNotEnrolled
		}
		if err := domain.CheckCompletable(info.Type); err != nil {
			return err
		}
		if res.Completion, err = l.repo.Complete(ctx, studentID, lessonID); err != nil {
			return err
		}
		completed, err := l.repo.CountCompleted(ctx, studentID, info.LessonIDs)
		if err != nil {
			return err
		}
		res.Progress = domain.Progress{Completed: completed, Total: len(info.LessonIDs)}
		res.Gamification, err = l.award(ctx, studentID, lessonID, res.Completion)
		return err
	})
	if err != nil {
		return CompletionResult{}, err
	}
	return res, nil
}

func (l *Learning) award(ctx context.Context, studentID, lessonID string, c domain.Completion) (domain.Gamification, error) {
	if l.gamification == nil {
		// Until DIP-39: nothing is awarded; level 1 is the first level.
		return domain.Gamification{Level: 1, Achievements: []domain.Achievement{}}, nil
	}
	g, err := l.gamification.LessonCompleted(ctx, studentID, lessonID, c.First, c.CompletedAt)
	if err != nil {
		return domain.Gamification{}, fmt.Errorf("award gamification: %w", err)
	}
	return g, nil
}
