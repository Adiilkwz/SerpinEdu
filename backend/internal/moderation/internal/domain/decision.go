// Package domain contains the rules of course moderation: decisions of administrators and
// the moderation queue (FR-ADM-01, FR-AUT-07). It imports only the standard library
// (ADR-0008).
package domain

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

// Decisions as the API names them (ModerationRequest.decision).
const (
	DecisionApprove = "approve"
	DecisionReject  = "reject"
)

// StatusPendingReview is the only status the moderation queue lists now.
const StatusPendingReview = "pending_review"

// Limits of the API contract.
const (
	MaxCommentLength = 2000
	DefaultPage      = 1
	DefaultPageSize  = 20
	MaxPageSize      = 100
)

// Field error codes of the API contract.
const (
	CodeRequired      = "required"
	CodeTooLong       = "too_long"
	CodeInvalidFormat = "invalid_format"
	CodeInvalidValue  = "invalid_value"
	CodeOutOfRange    = "out_of_range"
)

// Errors of the use cases. The HTTP adapter turns them into the error codes of the API.
var (
	ErrNotFound         = errors.New("not found")
	ErrNotPendingReview = errors.New("course not pending review")
)

// FieldError is a problem with one field of a request.
type FieldError struct {
	Field string
	Code  string
}

// ValidationError lists the invalid fields of a request.
type ValidationError struct {
	Fields []FieldError
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("invalid fields: %v", e.Fields)
}

type problems []FieldError

func (p *problems) add(field, code string) {
	*p = append(*p, FieldError{Field: field, Code: code})
}

func (p problems) err() error {
	if len(p) == 0 {
		return nil
	}
	return &ValidationError{Fields: p}
}

// Decision is the decision of an administrator on a course pending review.
type Decision struct {
	Approve bool
	// Comment is for the author; empty if there is none. A rejection always has one.
	Comment string
}

// NewDecision checks a decision as it comes from the request. The comment is trimmed; a
// rejection needs a comment, so that the author knows what to correct (FR-ADM-01).
func NewDecision(decision string, comment *string) (Decision, error) {
	var p problems
	var d Decision
	switch decision {
	case DecisionApprove:
		d.Approve = true
	case DecisionReject:
	case "":
		p.add("decision", CodeRequired)
	default:
		p.add("decision", CodeInvalidValue)
	}
	if comment != nil {
		d.Comment = strings.TrimSpace(*comment)
	}
	switch {
	case utf8.RuneCountInString(d.Comment) > MaxCommentLength:
		p.add("comment", CodeTooLong)
	case decision == DecisionReject && d.Comment == "":
		p.add("comment", CodeRequired)
	}
	if err := p.err(); err != nil {
		return Decision{}, err
	}
	return d, nil
}

// Stored is the value of the column moderation_decisions.decision.
func (d Decision) Stored() string {
	if d.Approve {
		return "approved"
	}
	return "rejected"
}

// Queue is a requested page of the moderation queue.
type Queue struct {
	Page     int
	PageSize int
}

// NewQueue checks the parameters of the queue: only the status pending_review is
// supported now; page starts at 1, page_size is 1–100.
func NewQueue(status string, page, pageSize int) (Queue, error) {
	var p problems
	if status != "" && status != StatusPendingReview {
		p.add("status", CodeInvalidValue)
	}
	if page < 1 {
		p.add("page", CodeOutOfRange)
	}
	if pageSize < 1 || pageSize > MaxPageSize {
		p.add("page_size", CodeOutOfRange)
	}
	if err := p.err(); err != nil {
		return Queue{}, err
	}
	return Queue{Page: page, PageSize: pageSize}, nil
}

// Offset is the number of courses before the requested page.
func (q Queue) Offset() int {
	return (q.Page - 1) * q.PageSize
}
