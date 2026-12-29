// Package usecase contains the use cases of course moderation and the ports they need
// (ADR-0008).
package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/moderation/internal/domain"
)

// Transactor runs work in one transaction (platform/database, ADR-0008 rule 4).
type Transactor interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// QueueCourse is a course of the queue as the course module reports it.
type QueueCourse struct {
	ID       string
	Title    string
	AuthorID string
	Category string // slug
}

// Courses is the part of the course module that moderation uses; the course module owns
// the courses and their status (architecture section 8.4).
type Courses interface {
	// PendingReview returns a page of the courses waiting for moderation and their number.
	PendingReview(ctx context.Context, offset, limit int) ([]QueueCourse, int, error)
	// ApplyDecision changes the status of a course pending review and returns the new one,
	// in the transaction of the context. It returns domain.ErrNotFound or
	// domain.ErrNotPendingReview.
	ApplyDecision(ctx context.Context, courseID string, approve bool) (string, error)
}

// Users returns the names of users (module user).
type Users interface {
	NamesByID(ctx context.Context, ids []string) (map[string]string, error)
}

// Repository stores the decisions (table moderation_decisions).
type Repository interface {
	// InsertDecision stores a decision and returns its time; comment is nil without one.
	InsertDecision(ctx context.Context, courseID, administratorID, decision string, comment *string) (time.Time, error)
	// LatestComment returns the comment of the latest decision on a course, or "".
	LatestComment(ctx context.Context, courseID string) (string, error)
}

// QueueItem is one course of the moderation queue.
type QueueItem struct {
	QueueCourse
	AuthorName string
}

// QueuePage is one page of the queue; Total counts all courses pending review.
type QueuePage struct {
	Items []QueueItem
	Total int
}

// Result is a recorded decision.
type Result struct {
	CourseID  string
	Status    string // published or rejected
	Comment   string // empty if there is none
	DecidedAt time.Time
}

// Moderation runs the use cases of administrators (FR-ADM-01). The role check is done by
// the router (NFR-SEC-03).
type Moderation struct {
	tx      Transactor
	courses Courses
	users   Users
	repo    Repository
}

// New creates the use cases.
func New(tx Transactor, courses Courses, users Users, repo Repository) *Moderation {
	return &Moderation{tx: tx, courses: courses, users: users, repo: repo}
}

// Queue returns a page of the courses waiting for moderation with the names of their
// authors.
func (m *Moderation) Queue(ctx context.Context, q domain.Queue) (QueuePage, error) {
	courses, total, err := m.courses.PendingReview(ctx, q.Offset(), q.PageSize)
	if err != nil {
		return QueuePage{}, fmt.Errorf("list pending courses: %w", err)
	}
	ids := make([]string, 0, len(courses))
	for _, c := range courses {
		ids = append(ids, c.AuthorID)
	}
	names, err := m.users.NamesByID(ctx, ids)
	if err != nil {
		return QueuePage{}, fmt.Errorf("look up author names: %w", err)
	}
	page := QueuePage{Items: make([]QueueItem, 0, len(courses)), Total: total}
	for _, c := range courses {
		page.Items = append(page.Items, QueueItem{QueueCourse: c, AuthorName: names[c.AuthorID]})
	}
	return page, nil
}

// Decide publishes or rejects a course pending review and records the decision in the
// same transaction, so the history always matches the status (architecture section 8.4).
func (m *Moderation) Decide(ctx context.Context, administratorID, courseID string, d domain.Decision) (Result, error) {
	res := Result{CourseID: courseID, Comment: d.Comment}
	var comment *string
	if d.Comment != "" {
		comment = &d.Comment
	}
	err := m.tx.WithinTx(ctx, func(ctx context.Context) error {
		var err error
		if res.Status, err = m.courses.ApplyDecision(ctx, courseID, d.Approve); err != nil {
			return err
		}
		res.DecidedAt, err = m.repo.InsertDecision(ctx, courseID, administratorID, d.Stored(), comment)
		return err
	})
	if err != nil {
		return Result{}, err
	}
	return res, nil
}

// LatestComment returns the comment of the latest decision on a course, or "".
func (m *Moderation) LatestComment(ctx context.Context, courseID string) (string, error) {
	return m.repo.LatestComment(ctx, courseID)
}
