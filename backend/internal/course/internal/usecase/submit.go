package usecase

import (
	"context"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/course/internal/domain"
)

// Submit sends an own draft or rejected course to moderation (FR-AUT-07). A course that
// misses required items gives a *domain.NotReadyError; a course that is already pending
// review or published gives domain.ErrNotEditable.
func (a *Authoring) Submit(ctx context.Context, authorID, courseID string) (string, error) {
	err := a.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := a.lockForChange(ctx, authorID, courseID); err != nil {
			return err
		}
		course, err := a.repo.LoadCourse(ctx, courseID)
		if err != nil {
			return err
		}
		if err := domain.CheckReadiness(course); err != nil {
			return err
		}
		return a.repo.SetStatus(ctx, courseID, domain.StatusPendingReview)
	})
	if err != nil {
		return "", err
	}
	return domain.StatusPendingReview, nil
}
