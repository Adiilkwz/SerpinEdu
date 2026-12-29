package postgres

import (
	"context"
	"fmt"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/course/internal/domain"
)

// SetStatus changes the status of a course (FR-AUT-07, FR-ADM-01). The first publication
// sets published_at; a later one keeps it. The caller holds the lock of the course row.
func (r *Repository) SetStatus(ctx context.Context, courseID, status string) error {
	tag, err := r.conn(ctx).Exec(ctx, `
		UPDATE courses
		SET status = $2,
		    updated_at = now(),
		    published_at = CASE WHEN $2 = 'published' THEN coalesce(published_at, now()) ELSE published_at END
		WHERE id = $1`, courseID, status)
	if err != nil {
		return fmt.Errorf("set course status: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
