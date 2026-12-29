// Package http contains the HTTP handlers of course moderation (backend/api/openapi.yaml,
// tag Moderation).
package http

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"time"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/moderation/internal/domain"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/moderation/internal/usecase"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/httpserver"
)

// Error codes of the API contract used by moderation.
const (
	codeValidationError        = "validation_error"
	codeUnauthorized           = "unauthorized"
	codeCourseNotPendingReview = "course_not_pending_review"
)

// maxBodyBytes limits a request; the comment is at most 2,000 characters.
const maxBodyBytes = 64 << 10

// CurrentUserFunc returns the ID of the user who sent the request; ok is false if the
// request has no valid access token. In the API it is httpserver.CurrentUserID.
type CurrentUserFunc func(r *http.Request) (userID string, ok bool)

// UseCases is the part of the moderation use cases the handlers call.
type UseCases interface {
	Queue(ctx context.Context, q domain.Queue) (usecase.QueuePage, error)
	Decide(ctx context.Context, administratorID, courseID string, d domain.Decision) (usecase.Result, error)
}

// Handler serves the moderation endpoints. The router lets only administrators in
// (NFR-SEC-03).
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

type userRefJSON struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type queueItemJSON struct {
	ID       string      `json:"id"`
	Title    string      `json:"title"`
	Author   userRefJSON `json:"author"`
	Category string      `json:"category"`
}

// ListCourses handles GET /admin/courses (listCoursesForModeration).
func (h *Handler) ListCourses(w http.ResponseWriter, r *http.Request) {
	q, details := parseQueue(r.URL.Query())
	if len(details) > 0 {
		httpserver.WriteError(w, http.StatusBadRequest, codeValidationError,
			"The request contains invalid fields.", details...)
		return
	}
	page, err := h.uc.Queue(r.Context(), q)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	items := make([]queueItemJSON, 0, len(page.Items))
	for _, c := range page.Items {
		items = append(items, queueItemJSON{
			ID: c.ID, Title: c.Title, Author: userRefJSON{ID: c.AuthorID, Name: c.AuthorName}, Category: c.Category,
		})
	}
	httpserver.WriteJSON(w, http.StatusOK, struct {
		Items    []queueItemJSON `json:"items"`
		Page     int             `json:"page"`
		PageSize int             `json:"page_size"`
		Total    int             `json:"total"`
	}{items, q.Page, q.PageSize, page.Total})
}

// parseQueue reads status, page and page_size. A missing page or page_size takes the
// default.
func parseQueue(v url.Values) (domain.Queue, []httpserver.FieldError) {
	var details []httpserver.FieldError
	page, ok := intParam(v, "page", domain.DefaultPage)
	if !ok {
		details = append(details, httpserver.FieldError{Field: "page", Code: domain.CodeInvalidFormat})
	}
	pageSize, ok := intParam(v, "page_size", domain.DefaultPageSize)
	if !ok {
		details = append(details, httpserver.FieldError{Field: "page_size", Code: domain.CodeInvalidFormat})
	}
	if len(details) > 0 {
		return domain.Queue{}, details
	}
	q, err := domain.NewQueue(v.Get("status"), page, pageSize)
	var verr *domain.ValidationError
	if errors.As(err, &verr) {
		return domain.Queue{}, fieldErrors(verr)
	}
	return q, nil
}

func intParam(v url.Values, name string, def int) (int, bool) {
	raw := v.Get(name)
	if raw == "" {
		return def, true
	}
	n, err := strconv.Atoi(raw)
	return n, err == nil
}

// Moderate handles POST /admin/courses/{course_id}/moderation (moderateCourse).
func (h *Handler) Moderate(w http.ResponseWriter, r *http.Request) {
	administratorID, ok := h.currentUser(r)
	if !ok {
		httpserver.WriteError(w, http.StatusUnauthorized, codeUnauthorized, "Log in to continue.")
		return
	}
	courseID := r.PathValue("course_id")
	if !uuidPattern.MatchString(courseID) {
		httpserver.WriteError(w, http.StatusNotFound, httpserver.CodeNotFound, "The requested resource was not found.")
		return
	}
	var body struct {
		Decision string  `json:"decision"`
		Comment  *string `json:"comment"`
	}
	if !decode(w, r, &body) {
		return
	}
	d, err := domain.NewDecision(body.Decision, body.Comment)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	res, err := h.uc.Decide(r.Context(), administratorID, courseID, d)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	out := struct {
		CourseID    string    `json:"course_id"`
		Status      string    `json:"status"`
		Comment     *string   `json:"comment"`
		ModeratedAt time.Time `json:"moderated_at"`
	}{CourseID: res.CourseID, Status: res.Status, ModeratedAt: res.DecidedAt.UTC()}
	if res.Comment != "" {
		out.Comment = &res.Comment
	}
	httpserver.WriteJSON(w, http.StatusOK, out)
}

// decode reads a JSON body into v. A body that is not valid JSON, or a field of a wrong
// type, gives 400 validation_error.
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(v)
	if err == nil {
		return true
	}
	var typeErr *json.UnmarshalTypeError
	var details []httpserver.FieldError
	if errors.As(err, &typeErr) && typeErr.Field != "" {
		details = append(details, httpserver.FieldError{Field: typeErr.Field, Code: domain.CodeInvalidFormat})
	}
	message := "The request contains invalid fields."
	if errors.Is(err, io.EOF) {
		message = "The request body is empty."
	}
	httpserver.WriteError(w, http.StatusBadRequest, codeValidationError, message, details...)
	return false
}

func fieldErrors(verr *domain.ValidationError) []httpserver.FieldError {
	details := make([]httpserver.FieldError, 0, len(verr.Fields))
	for _, f := range verr.Fields {
		details = append(details, httpserver.FieldError{Field: f.Field, Code: f.Code})
	}
	return details
}

// writeError turns an error of the use cases into a response of the API.
func (h *Handler) writeError(w http.ResponseWriter, r *http.Request, err error) {
	var verr *domain.ValidationError
	switch {
	case errors.As(err, &verr):
		httpserver.WriteError(w, http.StatusBadRequest, codeValidationError,
			"The request contains invalid fields.", fieldErrors(verr)...)
	case errors.Is(err, domain.ErrNotFound):
		httpserver.WriteError(w, http.StatusNotFound, httpserver.CodeNotFound, "The requested resource was not found.")
	case errors.Is(err, domain.ErrNotPendingReview):
		httpserver.WriteError(w, http.StatusConflict, codeCourseNotPendingReview,
			"Only a course pending review can be moderated.")
	default:
		h.logger.Error("moderation request failed", "method", r.Method, "path", r.URL.Path, "error", err)
		httpserver.WriteError(w, http.StatusInternalServerError, httpserver.CodeInternalError, "Internal server error.")
	}
}
