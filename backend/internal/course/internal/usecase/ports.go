// Package usecase contains the use cases of the course module for authors and the ports
// they need (ADR-0008).
package usecase

import (
	"context"
	"io"
	"time"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/course/internal/domain"
)

// Transactor runs work in one transaction (platform/database, ADR-0008 rule 4); an error
// from fn rolls it back.
type Transactor interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// Repository stores courses, modules and lessons (tables courses, course_modules, lessons).
// Methods called inside Transactor.WithinTx run in that transaction.
type Repository interface {
	// LockCourse returns the owner and the status of a course and locks the course row
	// until the transaction ends, so changes of one course do not overlap.
	LockCourse(ctx context.Context, courseID string) (domain.CourseHeader, error)
	// CourseOfModule and CourseOfLesson return the course that contains the item.
	CourseOfModule(ctx context.Context, moduleID string) (string, error)
	CourseOfLesson(ctx context.Context, lessonID string) (string, error)

	InsertCourse(ctx context.Context, authorID string, f domain.CourseFields) (string, error)
	LoadCourse(ctx context.Context, courseID string) (domain.Course, error)
	UpdateCourseFields(ctx context.Context, courseID string, f domain.CourseFields) error
	// TouchCourse sets updated_at of the course to now.
	TouchCourse(ctx context.Context, courseID string) error

	InsertModule(ctx context.Context, courseID, title string) (domain.Module, error)
	UpdateModuleTitle(ctx context.Context, moduleID, title string) (domain.Module, error)
	DeleteModule(ctx context.Context, moduleID string) error

	InsertLesson(ctx context.Context, moduleID string, l domain.Lesson) (domain.Lesson, error)
	LoadLesson(ctx context.Context, lessonID string) (domain.Lesson, error)
	UpdateLesson(ctx context.Context, lessonID string, l domain.Lesson) error
	DeleteLesson(ctx context.Context, lessonID string) error

	// SaveStructure stores the new order of modules and lessons.
	SaveStructure(ctx context.Context, courseID string, s domain.Structure) error

	// SetStatus changes the status of a course; publishing sets published_at once.
	SetStatus(ctx context.Context, courseID, status string) error
	// LoadPublishedCourse returns a published course that is not hidden, else ErrNotFound.
	LoadPublishedCourse(ctx context.Context, courseID string) (domain.Course, error)
	// PublishedPrice returns the price in cents of a published course that is not hidden,
	// else ErrNotFound.
	PublishedPrice(ctx context.Context, courseID string) (int, error)
	// LessonIDs returns all lesson IDs of a course in their order.
	LessonIDs(ctx context.Context, courseID string) ([]string, error)
	// PendingReview returns a page of the moderation queue and the size of the queue.
	PendingReview(ctx context.Context, offset, limit int) ([]domain.PendingCourse, int, error)
}

// Categories looks up categories in the catalog module, which owns them.
type Categories interface {
	// CategoryID returns the ID of the category with the slug; ok is false if there is none.
	CategoryID(ctx context.Context, slug string) (id string, ok bool, err error)
	// CategorySlug returns the slug of the category with the ID.
	CategorySlug(ctx context.Context, id string) (string, error)
}

// ModerationComments returns the comment of the latest moderation decision on a course
// (AuthorCourse.moderation_comment), or "" if there is none. It is implemented by the
// moderation module.
type ModerationComments interface {
	LatestComment(ctx context.Context, courseID string) (string, error)
}

// FileStorage keeps files in the object storage (platform/storage).
type FileStorage interface {
	Put(ctx context.Context, key, contentType string, body io.Reader, size int64) error
	Delete(ctx context.Context, key string) error
}

// CoverRepository stores the object key of a course cover.
type CoverRepository interface {
	// SetCover stores the new cover key of a course and returns the previous one ("" if
	// there was none).
	SetCover(ctx context.Context, courseID, key string) (previous string, err error)
}

// Users returns the names of users (module user).
type Users interface {
	NamesByID(ctx context.Context, ids []string) (map[string]string, error)
}

// Enrollments tells when a user enrolled in a course; ok is false if the user is not
// enrolled. It is implemented by the enrollment module.
type Enrollments interface {
	EnrolledAt(ctx context.Context, userID, courseID string) (at time.Time, ok bool, err error)
}

// Progress returns which of the course lessons a student has completed, in their order,
// and the progress in per cent (FR-LRN-07). It is implemented by the learning module.
type Progress interface {
	LessonProgress(ctx context.Context, studentID string, lessonIDs []string) (completed []string, percent int, err error)
}

// Students counts the students enrolled in a course. It is implemented by the enrollment
// module (DIP-38).
type Students interface {
	CountStudents(ctx context.Context, courseID string) (int, error)
}
