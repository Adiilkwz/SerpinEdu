package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/course/internal/domain"
)

// LoadPublishedCourse returns a course for its public page (FR-CAT-05): only a published
// course that the administrator has not hidden; any other gives domain.ErrNotFound.
func (r *Repository) LoadPublishedCourse(ctx context.Context, courseID string) (domain.Course, error) {
	var visible bool
	err := r.conn(ctx).QueryRow(ctx, `
		SELECT status = 'published' AND hidden_at IS NULL FROM courses WHERE id = $1`, courseID).Scan(&visible)
	if err != nil {
		return domain.Course{}, notFound(err)
	}
	if !visible {
		return domain.Course{}, domain.ErrNotFound
	}
	return r.LoadCourse(ctx, courseID)
}

// PublishedPrice returns the price in cents of a published course that is not hidden;
// any other course gives domain.ErrNotFound. A published course always has a price.
func (r *Repository) PublishedPrice(ctx context.Context, courseID string) (int, error) {
	var cents int
	err := r.conn(ctx).QueryRow(ctx, `
		SELECT price_cents FROM courses
		WHERE id = $1 AND status = 'published' AND hidden_at IS NULL`, courseID).Scan(&cents)
	if err != nil {
		return 0, notFound(err)
	}
	return cents, nil
}

// LessonIDs returns all lesson IDs of a course in their order: modules by position, then
// lessons by position.
func (r *Repository) LessonIDs(ctx context.Context, courseID string) ([]string, error) {
	rows, err := r.conn(ctx).Query(ctx, `
		SELECT l.id FROM lessons l JOIN course_modules m ON m.id = l.module_id
		WHERE m.course_id = $1
		ORDER BY m.position, l.position`, courseID)
	if err != nil {
		return nil, fmt.Errorf("query lessons: %w", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("read lessons: %w", err)
	}
	return ids, nil
}
