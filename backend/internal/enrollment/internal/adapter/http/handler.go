// Package http contains the HTTP handlers of enrolment (backend/api/openapi.yaml, tag
// Learning).
package http

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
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
	codeValidationError   = "validation_error"

	fieldInvalidFormat = "invalid_format"
	fieldOutOfRange    = "out_of_range"
)

// CurrentUserFunc returns the ID of the user who sent the request; ok is false if the
// request has no valid access token. In the API it is httpserver.CurrentUserID.
type CurrentUserFunc func(r *http.Request) (userID string, ok bool)

// CoverURLFunc returns the public address of a cover in the object storage.
type CoverURLFunc func(objectKey string) string

// UseCases is the part of the enrolment use cases the handlers call.
type UseCases interface {
	Enroll(ctx context.Context, userID, courseID string) (domain.Enrollment, error)
	MyEnrollments(ctx context.Context, userID string, page, pageSize int) (domain.MyEnrollmentPage, error)
}

// Handler serves the enrolment endpoints.
type Handler struct {
	uc          UseCases
	currentUser CurrentUserFunc
	coverURL    CoverURLFunc // may be nil; then no course has a cover address
	logger      *slog.Logger
}

// NewHandler creates the handlers.
func NewHandler(uc UseCases, currentUser CurrentUserFunc, coverURL CoverURLFunc, logger *slog.Logger) *Handler {
	return &Handler{uc: uc, currentUser: currentUser, coverURL: coverURL, logger: logger}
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

type userRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type money struct {
	Amount   int    `json:"amount"`
	Currency string `json:"currency"`
}

type rating struct {
	Average *float64 `json:"average"`
	Count   int      `json:"count"`
}

// courseSummaryJSON is CourseSummary of the contract, the same as in the catalog.
type courseSummaryJSON struct {
	ID            string  `json:"id"`
	Title         string  `json:"title"`
	Author        userRef `json:"author"`
	Category      string  `json:"category"`
	Level         string  `json:"level"`
	Language      string  `json:"language"`
	Price         money   `json:"price"`
	Rating        rating  `json:"rating"`
	StudentsCount int     `json:"students_count"`
	CoverURL      *string `json:"cover_url"`
}

type progressJSON struct {
	Completed int `json:"completed"`
	Total     int `json:"total"`
	Percent   int `json:"percent"`
}

type myEnrollmentJSON struct {
	Course     courseSummaryJSON `json:"course"`
	EnrolledAt time.Time         `json:"enrolled_at"`
	Progress   progressJSON      `json:"progress"`
}

type myEnrollmentPageJSON struct {
	Items    []myEnrollmentJSON `json:"items"`
	Page     int                `json:"page"`
	PageSize int                `json:"page_size"`
	Total    int                `json:"total"`
}

// ListMyEnrollments handles GET /me/enrollments?page=&page_size= (listMyEnrollments,
// FR-LRN-12).
func (h *Handler) ListMyEnrollments(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.currentUser(r)
	if !ok {
		httpserver.WriteError(w, http.StatusUnauthorized, codeUnauthorized, "Log in to continue.")
		return
	}
	q := r.URL.Query()
	page, pageOK := intParam(q, "page", domain.DefaultPage)
	size, sizeOK := intParam(q, "page_size", domain.DefaultPageSize)
	if !pageOK || !sizeOK {
		var details []httpserver.FieldError
		if !pageOK {
			details = append(details, httpserver.FieldError{Field: "page", Code: fieldInvalidFormat})
		}
		if !sizeOK {
			details = append(details, httpserver.FieldError{Field: "page_size", Code: fieldInvalidFormat})
		}
		httpserver.WriteError(w, http.StatusBadRequest, codeValidationError, "The request contains invalid fields.", details...)
		return
	}
	res, err := h.uc.MyEnrollments(r.Context(), userID, page, size)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	out := myEnrollmentPageJSON{Items: make([]myEnrollmentJSON, 0, len(res.Items)),
		Page: res.Page, PageSize: res.PageSize, Total: res.Total}
	for _, e := range res.Items {
		c := e.Course
		out.Items = append(out.Items, myEnrollmentJSON{
			Course: courseSummaryJSON{
				ID:       c.ID,
				Title:    c.Title,
				Author:   userRef{ID: c.AuthorID, Name: c.AuthorName},
				Category: c.CategorySlug,
				Level:    c.Level,
				Language: c.Language,
				Price:    money{Amount: c.PriceCents, Currency: c.Currency},
				// Reviews (FR-LRN-11) are added later; until then no course has a rating.
				Rating:        rating{Average: nil, Count: 0},
				StudentsCount: c.StudentsCount,
				CoverURL:      h.cover(c.CoverObjectKey),
			},
			EnrolledAt: e.EnrolledAt.UTC(),
			Progress:   progressJSON{Completed: e.Progress.Completed, Total: e.Progress.Total, Percent: e.Progress.Percent},
		})
	}
	httpserver.WriteJSON(w, http.StatusOK, out)
}

// intParam returns the integer value of a query parameter, or def if it is missing.
func intParam(q url.Values, name string, def int) (int, bool) {
	raw := q.Get(name)
	if raw == "" {
		return def, true
	}
	n, err := strconv.Atoi(raw)
	return n, err == nil
}

func (h *Handler) cover(objectKey string) *string {
	if objectKey == "" || h.coverURL == nil {
		return nil
	}
	u := h.coverURL(objectKey)
	if u == "" {
		return nil
	}
	return &u
}

// writeError turns an error of the use cases into a response of the API.
func (h *Handler) writeError(w http.ResponseWriter, r *http.Request, err error) {
	var outOfRange domain.ErrPageOutOfRange
	switch {
	case errors.As(err, &outOfRange):
		details := make([]httpserver.FieldError, 0, len(outOfRange.Fields))
		for _, f := range outOfRange.Fields {
			details = append(details, httpserver.FieldError{Field: f, Code: fieldOutOfRange})
		}
		httpserver.WriteError(w, http.StatusBadRequest, codeValidationError, "The request contains invalid fields.", details...)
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
