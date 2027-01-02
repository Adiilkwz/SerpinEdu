// Package postgres implements the repository of the enrollment module with PostgreSQL
// (table enrollments, migration 000005).
package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/enrollment/internal/domain"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/database"
)

// uniqueViolation is the SQLSTATE of a broken unique key.
const uniqueViolation = "23505"

// Repository stores enrolments. Every method runs in the transaction of the context, if
// there is one (database.Conn, ADR-0008 rule 4).
type Repository struct {
	db database.DB
}

// New creates the repository.
func New(db database.DB) *Repository {
	return &Repository{db: db}
}

// Insert enrols a student in a course.
func (r *Repository) Insert(ctx context.Context, studentID, courseID string) (domain.Enrollment, error) {
	e := domain.Enrollment{StudentID: studentID, CourseID: courseID}
	err := database.Conn(ctx, r.db).QueryRow(ctx, `
		INSERT INTO enrollments (student_id, course_id) VALUES ($1, $2)
		RETURNING created_at`, studentID, courseID).Scan(&e.EnrolledAt)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
		return domain.Enrollment{}, domain.ErrAlreadyEnrolled
	}
	if err != nil {
		return domain.Enrollment{}, fmt.Errorf("insert enrollment: %w", err)
	}
	return e, nil
}

// CountStudents returns the number of students enrolled in a course.
func (r *Repository) CountStudents(ctx context.Context, courseID string) (int, error) {
	var n int
	err := database.Conn(ctx, r.db).QueryRow(ctx,
		`SELECT count(*) FROM enrollments WHERE course_id = $1`, courseID).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("count students: %w", err)
	}
	return n, nil
}

// IsEnrolled reports whether a student is enrolled in a course.
func (r *Repository) IsEnrolled(ctx context.Context, studentID, courseID string) (bool, error) {
	var enrolled bool
	err := database.Conn(ctx, r.db).QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM enrollments WHERE student_id = $1 AND course_id = $2)`,
		studentID, courseID).Scan(&enrolled)
	if err != nil {
		return false, fmt.Errorf("check enrollment: %w", err)
	}
	return enrolled, nil
}

// EnrolledAt returns when a student enrolled in a course; ok is false if they did not.
func (r *Repository) EnrolledAt(ctx context.Context, studentID, courseID string) (time.Time, bool, error) {
	var at time.Time
	err := database.Conn(ctx, r.db).QueryRow(ctx,
		`SELECT created_at FROM enrollments WHERE student_id = $1 AND course_id = $2`,
		studentID, courseID).Scan(&at)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, false, nil
	}
	if err != nil {
		return time.Time{}, false, fmt.Errorf("look up enrollment: %w", err)
	}
	return at, true, nil
}

// ListByStudent returns a page of the enrolments of a student, the newest first, and the
// number of all their enrolments.
func (r *Repository) ListByStudent(ctx context.Context, studentID string, limit, offset int) ([]domain.Enrollment, int, error) {
	conn := database.Conn(ctx, r.db)
	var total int
	if err := conn.QueryRow(ctx,
		`SELECT count(*) FROM enrollments WHERE student_id = $1`, studentID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count enrollments: %w", err)
	}
	// id breaks ties, so the order of the pages is stable.
	rows, err := conn.Query(ctx, `
		SELECT course_id, created_at FROM enrollments WHERE student_id = $1
		ORDER BY created_at DESC, id DESC
		LIMIT $2 OFFSET $3`, studentID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("query enrollments: %w", err)
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Enrollment, error) {
		e := domain.Enrollment{StudentID: studentID}
		err := row.Scan(&e.CourseID, &e.EnrolledAt)
		return e, err
	})
	if err != nil {
		return nil, 0, fmt.Errorf("read enrollments: %w", err)
	}
	return items, total, nil
}
