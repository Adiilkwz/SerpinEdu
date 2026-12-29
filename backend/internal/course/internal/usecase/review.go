package usecase

import (
	"context"
	"fmt"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/course/internal/domain"
)

// PendingCourse is a course in the moderation queue with the slug of its category.
type PendingCourse struct {
	domain.PendingCourse
	CategorySlug string
}

// Review gives the moderation module what it needs from courses (FR-ADM-01): the queue,
// the whole course, and the change of the status after a decision. The role check is done
// by the router (NFR-SEC-03).
type Review struct {
	authoring *Authoring
}

// NewReview creates the use cases; they share the ports of the authoring use cases.
func NewReview(authoring *Authoring) *Review {
	return &Review{authoring: authoring}
}

// PendingReview returns a page of the moderation queue and the size of the queue.
func (rv *Review) PendingReview(ctx context.Context, offset, limit int) ([]PendingCourse, int, error) {
	courses, total, err := rv.authoring.repo.PendingReview(ctx, offset, limit)
	if err != nil {
		return nil, 0, err
	}
	out := make([]PendingCourse, 0, len(courses))
	slugs := map[string]string{} // a page often has several courses of one category
	for _, c := range courses {
		slug, ok := slugs[c.CategoryID]
		if !ok {
			if slug, err = rv.authoring.categories.CategorySlug(ctx, c.CategoryID); err != nil {
				return nil, 0, fmt.Errorf("look up category slug: %w", err)
			}
			slugs[c.CategoryID] = slug
		}
		out = append(out, PendingCourse{PendingCourse: c, CategorySlug: slug})
	}
	return out, total, nil
}

// CourseForReview returns a course in any status with all its modules and lessons.
func (rv *Review) CourseForReview(ctx context.Context, courseID string) (AuthorCourse, error) {
	return rv.authoring.load(ctx, courseID)
}

// ApplyDecision publishes or rejects a course that is pending review and returns the new
// status. It runs in the transaction of the context, so the moderation module records the
// decision together with the change (architecture section 8.4).
func (rv *Review) ApplyDecision(ctx context.Context, courseID string, approve bool) (string, error) {
	h, err := rv.authoring.repo.LockCourse(ctx, courseID)
	if err != nil {
		return "", err
	}
	if h.Status != domain.StatusPendingReview {
		return "", domain.ErrNotPendingReview
	}
	status := domain.StatusRejected
	if approve {
		status = domain.StatusPublished
	}
	if err := rv.authoring.repo.SetStatus(ctx, courseID, status); err != nil {
		return "", err
	}
	return status, nil
}
