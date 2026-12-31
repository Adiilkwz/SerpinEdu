// Package domain contains the rules of enrolment in courses (FR-LRN-01, FR-ACC-02). It
// imports only the standard library (ADR-0008).
package domain

import (
	"errors"
	"time"
)

// Errors of the use cases. The HTTP adapter turns them into the error codes of the API.
var (
	ErrNotFound          = errors.New("course not found")
	ErrEmailNotConfirmed = errors.New("email not confirmed")
	ErrPaymentRequired   = errors.New("payment required")
	ErrAlreadyEnrolled   = errors.New("already enrolled")
)

// Enrollment is the enrolment of a student in a course.
type Enrollment struct {
	StudentID  string
	CourseID   string
	EnrolledAt time.Time
}

// CheckEnrollment returns why a user cannot enrol in a published course, or nil: the email
// must be confirmed (FR-ACC-02), and only a free course can be joined with one action; a
// paid course is bought first (FR-LRN-02, added later).
func CheckEnrollment(emailConfirmed bool, priceCents int) error {
	if !emailConfirmed {
		return ErrEmailNotConfirmed
	}
	if priceCents != 0 {
		return ErrPaymentRequired
	}
	return nil
}
