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
	// ListByStudent returns a page of the enrolments of a student, the newest first, and the
	// number of all their enrolments.
	ListByStudent(ctx context.Context, studentID string, limit, offset int) ([]domain.Enrollment, int, error)
}

// Catalog returns the catalog data of courses by ID; a course that is not in the catalog
// is left out (module catalog).
type Catalog interface {
	CourseCards(ctx context.Context, courseIDs []string) (map[string]domain.CourseCard, error)
}

// Progress returns the progress of a student in a course (modules course and learning).
type Progress interface {
	CourseProgress(ctx context.Context, studentID, courseID string) (domain.Progress, error)
}

// Enrollments runs the use cases of enrolment. The role check is done by the router
// (NFR-SEC-03).
type Enrollments struct {
	courses  Courses
	users    Users
	repo     Repository
	catalog  Catalog
	progress Progress
}

// New creates the use cases.
func New(courses Courses, users Users, repo Repository, catalog Catalog, progress Progress) *Enrollments {
	return &Enrollments{courses: courses, users: users, repo: repo, catalog: catalog, progress: progress}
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

// MyEnrollments returns a page of "My learning" (FR-LRN-12): the courses of the user, the
// newest enrolment first, each with the progress (FR-LRN-07). A course that is no longer in
// the catalog is left out of the page.
func (e *Enrollments) MyEnrollments(ctx context.Context, userID string, page, pageSize int) (domain.MyEnrollmentPage, error) {
	if err := domain.CheckPage(page, pageSize); err != nil {
		return domain.MyEnrollmentPage{}, err
	}
	rows, total, err := e.repo.ListByStudent(ctx, userID, pageSize, (page-1)*pageSize)
	if err != nil {
		return domain.MyEnrollmentPage{}, err
	}
	out := domain.MyEnrollmentPage{Items: make([]domain.MyEnrollment, 0, len(rows)), Page: page, PageSize: pageSize, Total: total}
	if len(rows) == 0 {
		return out, nil
	}
	ids := make([]string, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.CourseID)
	}
	cards, err := e.catalog.CourseCards(ctx, ids)
	if err != nil {
		return domain.MyEnrollmentPage{}, fmt.Errorf("read courses: %w", err)
	}
	for _, r := range rows {
		card, ok := cards[r.CourseID]
		if !ok {
			continue
		}
		p, err := e.progress.CourseProgress(ctx, userID, r.CourseID)
		if err != nil {
			return domain.MyEnrollmentPage{}, fmt.Errorf("read progress: %w", err)
		}
		out.Items = append(out.Items, domain.MyEnrollment{Course: card, EnrolledAt: r.EnrolledAt, Progress: p})
	}
	return out, nil
}
