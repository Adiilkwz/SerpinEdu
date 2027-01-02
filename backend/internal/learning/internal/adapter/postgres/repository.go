// Package postgres implements the repository of the learning module with PostgreSQL
// (table lesson_completions, migration 000005).
package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/learning/internal/domain"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/database"
)

// Repository stores lesson completions. Every method runs in the transaction of the
// context, if there is one (database.Conn, ADR-0008 rule 4).
type Repository struct {
	db database.DB
}

// New creates the repository.
func New(db database.DB) *Repository {
	return &Repository{db: db}
}

// Complete records a completion. The unique key (student_id, lesson_id) keeps one row per
// lesson, also for parallel requests, so XP cannot be awarded twice (NFR-REL-02).
func (r *Repository) Complete(ctx context.Context, studentID, lessonID string) (domain.Completion, error) {
	c := domain.Completion{LessonID: lessonID, First: true}
	conn := database.Conn(ctx, r.db)
	err := conn.QueryRow(ctx, `
		INSERT INTO lesson_completions (student_id, lesson_id) VALUES ($1, $2)
		ON CONFLICT (student_id, lesson_id) DO NOTHING
		RETURNING completed_at`, studentID, lessonID).Scan(&c.CompletedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		c.First = false
		err = conn.QueryRow(ctx, `
			SELECT completed_at FROM lesson_completions WHERE student_id = $1 AND lesson_id = $2`,
			studentID, lessonID).Scan(&c.CompletedAt)
	}
	if err != nil {
		return domain.Completion{}, fmt.Errorf("record completion: %w", err)
	}
	return c, nil
}

// IsCompleted reports whether the student has completed the lesson.
func (r *Repository) IsCompleted(ctx context.Context, studentID, lessonID string) (bool, error) {
	var done bool
	err := database.Conn(ctx, r.db).QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM lesson_completions WHERE student_id = $1 AND lesson_id = $2)`,
		studentID, lessonID).Scan(&done)
	if err != nil {
		return false, fmt.Errorf("check completion: %w", err)
	}
	return done, nil
}

// CountCompleted returns how many of the lessons the student has completed. The lesson IDs
// come from the course module, which owns the lessons.
func (r *Repository) CountCompleted(ctx context.Context, studentID string, lessonIDs []string) (int, error) {
	var n int
	err := database.Conn(ctx, r.db).QueryRow(ctx, `
		SELECT count(*) FROM lesson_completions WHERE student_id = $1 AND lesson_id = ANY($2::uuid[])`,
		studentID, lessonIDs).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("count completions: %w", err)
	}
	return n, nil
}

// CompletedOf returns which of the lessons the student has completed, in the order of
// lessonIDs.
func (r *Repository) CompletedOf(ctx context.Context, studentID string, lessonIDs []string) ([]string, error) {
	rows, err := database.Conn(ctx, r.db).Query(ctx, `
		SELECT lesson_id FROM lesson_completions WHERE student_id = $1 AND lesson_id = ANY($2::uuid[])`,
		studentID, lessonIDs)
	if err != nil {
		return nil, fmt.Errorf("query completions: %w", err)
	}
	done, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("read completions: %w", err)
	}
	set := make(map[string]bool, len(done))
	for _, id := range done {
		set[id] = true
	}
	out := make([]string, 0, len(done))
	for _, id := range lessonIDs {
		if set[id] {
			out = append(out, id)
		}
	}
	return out, nil
}
