// Package usecase contains the use cases of enrolment and the ports they need (ADR-0008).
package usecase

import (
	"context"
	"fmt"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/enrollment/internal/domain"
)

// Courses is the part of the course module that enrolment uses.
type Courses interface {
	// PublishedPrice returns the price in cents of a published course that is not hidden;
	// any other course gives domain.ErrNotFound.
	PublishedPrice(ctx context.Context, courseID string) (int, error)
}

// Users tells whether the email of a user is confirmed (module user).
type Users interface {
	EmailConfirmed(ctx context.Context, userID string) (bool, error)
}

// Repository stores enrolments (table enrollments).
type Repository interface {
	// Insert enrols a student and returns the enrolment; a second enrolment in the same
	// course gives domain.ErrAlreadyEnrolled.
	Insert(ctx context.Context, studentID, courseID string) (domain.Enrollment, error)
	// CountStudents returns the number of students enrolled in a course.
	CountStudents(ctx context.Context, courseID string) (int, error)
}

// Enrollments runs the use cases of enrolment. The role check is done by the router
// (NFR-SEC-03).
type Enrollments struct {
	courses Courses
	users   Users
	repo    Repository
}

// New creates the use cases.
func New(courses Courses, users Users, repo Repository) *Enrollments {
	return &Enrollments{courses: courses, users: users, repo: repo}
}

// Enroll enrols the user in a free published course with one action (FR-LRN-01). A course
// that is not public gives domain.ErrNotFound, so a draft cannot be told from a missing one.
func (e *Enrollments) Enroll(ctx context.Context, userID, courseID string) (domain.Enrollment, error) {
	price, err := e.courses.PublishedPrice(ctx, courseID)
	if err != nil {
		return domain.Enrollment{}, err
	}
	confirmed, err := e.users.EmailConfirmed(ctx, userID)
	if err != nil {
		return domain.Enrollment{}, fmt.Errorf("look up email confirmation: %w", err)
	}
	if err := domain.CheckEnrollment(confirmed, price); err != nil {
		return domain.Enrollment{}, err
	}
	// The unique key (student_id, course_id) settles two parallel requests: one of them
	// gets ErrAlreadyEnrolled.
	return e.repo.Insert(ctx, userID, courseID)
}

// CountStudents returns the number of students enrolled in a course.
func (e *Enrollments) CountStudents(ctx context.Context, courseID string) (int, error) {
	return e.repo.CountStudents(ctx, courseID)
}
