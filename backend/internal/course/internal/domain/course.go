// Package domain contains the entities and rules of courses and their structure: course
// fields, statuses, modules and lessons (FR-AUT-02 – FR-AUT-04, FR-AUT-07). It imports only
// the standard library (ADR-0008).
package domain

import (
	"errors"
	"time"
)

// Course statuses (FR-AUT-07).
const (
	StatusDraft         = "draft"
	StatusPendingReview = "pending_review"
	StatusPublished     = "published"
	StatusRejected      = "rejected"
)

// Lesson types (FR-AUT-04).
const (
	LessonVideo = "video"
	LessonText  = "text"
	LessonTest  = "test"
)

// Errors of the use cases. The HTTP adapter turns them into the error codes of the API.
var (
	ErrNotFound    = errors.New("not found")
	ErrForbidden   = errors.New("forbidden")
	ErrNotEditable = errors.New("course not editable")
)

// Editable reports whether the author may change a course in this status: only drafts and
// rejected courses can be changed (FR-AUT-07).
func Editable(status string) bool {
	return status == StatusDraft || status == StatusRejected
}

// Price is an amount in cents with its currency; 0 means a free course (FR-AUT-02).
type Price struct {
	AmountCents int
	Currency    string
}

// CourseFields are the fields of a course that the author fills in (FR-AUT-02). A nil
// pointer means the field is empty; only the title and the category are always set.
type CourseFields struct {
	Title          string
	CategoryID     string
	Description    *string
	Level          *string
	Language       *string
	TargetAudience *string
	Price          *Price
}

// CourseHeader is what the access checks need: the owner and the status.
type CourseHeader struct {
	ID       string
	AuthorID string
	Status   string
}

// CheckAuthorAccess returns ErrForbidden if the user is not the author of the course
// (NFR-SEC-03) and ErrNotEditable if the course cannot be changed (FR-AUT-07).
func (h CourseHeader) CheckAuthorAccess(userID string, change bool) error {
	if h.AuthorID != userID {
		return ErrForbidden
	}
	if change && !Editable(h.Status) {
		return ErrNotEditable
	}
	return nil
}

// Course is a course with its modules and lessons in their order.
type Course struct {
	CourseHeader
	CourseFields
	CoverObjectKey string // empty if there is no cover
	CreatedAt      time.Time
	UpdatedAt      time.Time
	Modules        []Module
}

// Module is a module of a course with its lessons in their order.
type Module struct {
	ID      string
	Title   string
	Lessons []Lesson
}

// Lesson is a lesson of a module. A video lesson has only VideoURL, a text lesson only
// TextContent, a test lesson neither (its questions come with tests, FR-AUT-05).
type Lesson struct {
	ID          string
	Title       string
	Type        string
	VideoURL    *string
	TextContent *string
}

// Structure is the new order of all modules of a course and of the lessons in each module
// (FR-AUT-03).
type Structure []StructureModule

// StructureModule is one module of a Structure with its lessons in the new order.
type StructureModule struct {
	ID        string
	LessonIDs []string
}
