// Package http contains the HTTP handlers of enrolment (backend/api/openapi.yaml, tag
// Learning).
package http

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"time"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/enrollment/internal/domain"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/httpserver"
)

// Error codes of the API contract used by enrolment.
const (
	codeUnauthorized      = "unauthorized"
	codeEmailNotConfirmed = "email_not_confirmed"
	codePaymentRequired   = "payment_required"
	codeAlreadyEnrolled   = "already_enrolled"
)

// CurrentUserFunc returns the ID of the user who sent the request; ok is false if the
// request has no valid access token. In the API it is httpserver.CurrentUserID.
type CurrentUserFunc func(r *http.Request) (userID string, ok bool)

// UseCases is the part of the enrolment use cases the handlers call.
type UseCases interface {
	Enroll(ctx context.Context, userID, courseID string) (domain.Enrollment, error)
}

// Handler serves the enrolment endpoints.
type Handler struct {
	uc          UseCases
	currentUser CurrentUserFunc
	logger      *slog.Logger
}

// NewHandler creates the handlers.
func NewHandler(uc UseCases, currentUser CurrentUserFunc, logger *slog.Logger) *Handler {
	return &Handler{uc: uc, currentUser: currentUser, logger: logger}
}

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// Enroll handles POST /courses/{course_id}/enrollment (enrollInCourse).
func (h *Handler) Enroll(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.currentUser(r)
	if !ok {
		httpserver.WriteError(w, http.StatusUnauthorized, codeUnauthorized, "Log in to continue.")
		return
	}
	courseID := r.PathValue("course_id")
	if !uuidPattern.MatchString(courseID) {
		httpserver.WriteError(w, http.StatusNotFound, httpserver.CodeNotFound, "The requested resource was not found.")
		return
	}
	e, err := h.uc.Enroll(r.Context(), userID, courseID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	// A new enrolment has no completed lessons yet.
	httpserver.WriteJSON(w, http.StatusCreated, struct {
		CourseID        string    `json:"course_id"`
		ProgressPercent int       `json:"progress_percent"`
		EnrolledAt      time.Time `json:"enrolled_at"`
	}{e.CourseID, 0, e.EnrolledAt.UTC()})
}

// writeError turns an error of the use cases into a response of the API.
func (h *Handler) writeError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		httpserver.WriteError(w, http.StatusNotFound, httpserver.CodeNotFound, "The requested resource was not found.")
	case errors.Is(err, domain.ErrEmailNotConfirmed):
		httpserver.WriteError(w, http.StatusForbidden, codeEmailNotConfirmed,
			"Confirm your email before enrolling in courses.")
	case errors.Is(err, domain.ErrPaymentRequired):
		httpserver.WriteError(w, http.StatusConflict, codePaymentRequired, "This course is paid. Buy it to enrol.")
	case errors.Is(err, domain.ErrAlreadyEnrolled):
		httpserver.WriteError(w, http.StatusConflict, codeAlreadyEnrolled, "You are already enrolled in this course.")
	default:
		h.logger.Error("enrollment request failed", "method", r.Method, "path", r.URL.Path, "error", err)
		httpserver.WriteError(w, http.StatusInternalServerError, httpserver.CodeInternalError, "Internal server error.")
	}
}
