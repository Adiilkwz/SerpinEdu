package postgres

import (
	"context"
	"fmt"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/course/internal/domain"
)

// PendingReview returns a page of the courses waiting for moderation, the one that changed
// longest ago first, and the number of all such courses (FR-ADM-01).
func (r *Repository) PendingReview(ctx context.Context, offset, limit int) ([]domain.PendingCourse, int, error) {
	rows, err := r.conn(ctx).Query(ctx, `
		SELECT id, title, author_id, category_id, count(*) OVER ()
		FROM courses
		WHERE status = 'pending_review'
		ORDER BY updated_at, id
		OFFSET $1 LIMIT $2`, offset, limit)
	if err != nil {
		return nil, 0, fmt.Errorf("list pending courses: %w", err)
	}
	defer rows.Close()

	courses := []domain.PendingCourse{}
	total := 0
	for rows.Next() {
		var c domain.PendingCourse
		if err := rows.Scan(&c.ID, &c.Title, &c.AuthorID, &c.CategoryID, &total); err != nil {
			return nil, 0, fmt.Errorf("read pending course: %w", err)
		}
		courses = append(courses, c)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list pending courses: %w", err)
	}
	if len(courses) == 0 && offset > 0 {
		// count(*) OVER () has no row to report on a page after the last one.
		if err := r.conn(ctx).QueryRow(ctx,
			`SELECT count(*) FROM courses WHERE status = 'pending_review'`).Scan(&total); err != nil {
			return nil, 0, fmt.Errorf("count pending courses: %w", err)
		}
	}
	return courses, total, nil
}
