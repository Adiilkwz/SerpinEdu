package domain

import "errors"

// ErrNotPendingReview means that a moderation decision was made on a course that is not
// waiting for one (FR-ADM-01).
var ErrNotPendingReview = errors.New("course not pending review")

// PendingCourse is a course in the moderation queue (FR-ADM-01).
type PendingCourse struct {
	ID         string
	Title      string
	AuthorID   string
	CategoryID string
}
