package http

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/course/internal/usecase"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/httpserver"
)

// ReviewUseCase returns a course for the administrator.
type ReviewUseCase interface {
	CourseForReview(ctx context.Context, courseID string) (usecase.AuthorCourse, error)
}

// ReviewHandler serves the course page of the moderation (tag Moderation in the contract).
// The router lets only administrators in (NFR-SEC-03).
type ReviewHandler struct {
	uc       ReviewUseCase
	coverURL CoverURLFunc
	errors   *Handler // the error mapping of the course builder
}

// NewReviewHandler creates the handler.
func NewReviewHandler(uc ReviewUseCase, coverURL CoverURLFunc, logger *slog.Logger) *ReviewHandler {
	return &ReviewHandler{uc: uc, coverURL: coverURL, errors: &Handler{logger: logger}}
}

// GetCourse handles GET /admin/courses/{course_id} (getCourseForModeration): the whole
// course in any status (FR-ADM-01).
func (h *ReviewHandler) GetCourse(w http.ResponseWriter, r *http.Request) {
	courseID := r.PathValue("course_id")
	if !uuidPattern.MatchString(courseID) {
		httpserver.WriteError(w, http.StatusNotFound, httpserver.CodeNotFound, "The requested resource was not found.")
		return
	}
	course, err := h.uc.CourseForReview(r.Context(), courseID)
	if err != nil {
		h.errors.writeError(w, r, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, authorCourseToJSON(course, h.coverURL))
}
