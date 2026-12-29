package postgres

import (
	"context"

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
