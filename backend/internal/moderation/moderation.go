// Package moderation is the public API of the moderation module: the moderation queue and
// the decisions of administrators on courses (FR-ADM-01, FR-AUT-07; architecture sections 6
// and 8.4). Other code uses only this package (ADR-0008).
package moderation

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/course"
	moderationhttp "github.com/Adiilkwz/SerpinEdu/backend/internal/moderation/internal/adapter/http"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/moderation/internal/adapter/postgres"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/moderation/internal/domain"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/moderation/internal/usecase"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/database"
)

// Comments returns the moderation comment of a course for the course module
// (AuthorCourse.moderation_comment). It is created before the course module, which needs
// it, while the rest of moderation needs the course module.
type Comments struct {
	repo *postgres.Repository
}

// NewComments creates the comments.
func NewComments(db database.DB) *Comments {
	return &Comments{repo: postgres.New(db)}
}

// LatestComment returns the comment of the latest decision on a course, or "".
func (c *Comments) LatestComment(ctx context.Context, courseID string) (string, error) {
	return c.repo.LatestComment(ctx, courseID)
}

// Users returns the names of users (module user).
type Users = usecase.Users

// CurrentUserFunc returns the ID of the user who sent a request.
type CurrentUserFunc = moderationhttp.CurrentUserFunc

// Deps are what the moderation module needs from the composition root (cmd/api).
type Deps struct {
	DB          database.DB
	Tx          usecase.Transactor
	Courses     *course.Module
	Users       Users
	CurrentUser CurrentUserFunc
	Logger      *slog.Logger
}

// Module is the moderation module.
type Module struct {
	handler *moderationhttp.Handler
}

// New creates the moderation module.
func New(d Deps) *Module {
	uc := usecase.New(d.Tx, courses{d.Courses}, d.Users, postgres.New(d.DB))
	return &Module{handler: moderationhttp.NewHandler(uc, d.CurrentUser, d.Logger)}
}

// ListCoursesHandler handles GET /admin/courses (listCoursesForModeration).
func (m *Module) ListCoursesHandler() http.HandlerFunc {
	return m.handler.ListCourses
}

// ModerateHandler handles POST /admin/courses/{course_id}/moderation (moderateCourse).
func (m *Module) ModerateHandler() http.HandlerFunc {
	return m.handler.Moderate
}

// courses adapts the public API of the course module to the port of the use cases.
type courses struct {
	m *course.Module
}

func (c courses) PendingReview(ctx context.Context, offset, limit int) ([]usecase.QueueCourse, int, error) {
	pending, total, err := c.m.PendingReview(ctx, offset, limit)
	if err != nil {
		return nil, 0, err
	}
	out := make([]usecase.QueueCourse, 0, len(pending))
	for _, p := range pending {
		out = append(out, usecase.QueueCourse{ID: p.ID, Title: p.Title, AuthorID: p.AuthorID, Category: p.CategorySlug})
	}
	return out, total, nil
}

func (c courses) ApplyDecision(ctx context.Context, courseID string, approve bool) (string, error) {
	status, err := c.m.ApplyDecision(ctx, courseID, approve)
	switch {
	case errors.Is(err, course.ErrNotFound):
		return "", domain.ErrNotFound
	case errors.Is(err, course.ErrNotPendingReview):
		return "", domain.ErrNotPendingReview
	}
	return status, err
}
