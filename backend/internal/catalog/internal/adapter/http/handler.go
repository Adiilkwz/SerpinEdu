// Package http contains the HTTP handlers of the catalog: GET /categories and GET /courses
// (backend/api/openapi.yaml, operations listCategories and listCourses).
package http

import (
	"context"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/catalog/internal/domain"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/httpserver"
)

// Error and field codes of the API contract used by the catalog.
const (
	codeValidationError = "validation_error"
	fieldTooLong        = "too_long"
	fieldInvalidFormat  = "invalid_format"
	fieldOutOfRange     = "out_of_range"
)

// UseCases is the part of the catalog use cases the handlers call.
type UseCases interface {
	ListCategories(ctx context.Context) ([]domain.Category, error)
	ListCourses(ctx context.Context, s domain.Search) (domain.CoursePage, error)
}

// CoverURLFunc returns the address of a cover image that the browser can open
// (ADR-0010), or "" if there is none.
type CoverURLFunc func(objectKey string) string

// Handler serves the catalog endpoints.
type Handler struct {
	uc       UseCases
	coverURL CoverURLFunc
	logger   *slog.Logger
}

// NewHandler creates the handlers.
func NewHandler(uc UseCases, coverURL CoverURLFunc, logger *slog.Logger) *Handler {
	return &Handler{uc: uc, coverURL: coverURL, logger: logger}
}

type localizedName struct {
	EN string `json:"en"`
	RU string `json:"ru"`
}

type categoryJSON struct {
	Slug string        `json:"slug"`
	Name localizedName `json:"name"`
}

type categoryList struct {
	Items []categoryJSON `json:"items"`
}

// ListCategories handles GET /categories.
func (h *Handler) ListCategories(w http.ResponseWriter, r *http.Request) {
	cats, err := h.uc.ListCategories(r.Context())
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	resp := categoryList{Items: make([]categoryJSON, 0, len(cats))}
	for _, c := range cats {
		resp.Items = append(resp.Items, categoryJSON{Slug: c.Slug, Name: localizedName{EN: c.NameEN, RU: c.NameRU}})
	}
	httpserver.WriteJSON(w, http.StatusOK, resp)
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

type coursePageJSON struct {
	Items    []courseSummaryJSON `json:"items"`
	Page     int                 `json:"page"`
	PageSize int                 `json:"page_size"`
	Total    int                 `json:"total"`
}

// ListCourses handles GET /courses?q=&page=&page_size=.
func (h *Handler) ListCourses(w http.ResponseWriter, r *http.Request) {
	search, details := parseSearch(r.URL.Query())
	if len(details) > 0 {
		httpserver.WriteError(w, http.StatusBadRequest, codeValidationError,
			"The request contains invalid fields.", details...)
		return
	}

	page, err := h.uc.ListCourses(r.Context(), search)
	if err != nil {
		h.internalError(w, r, err)
		return
	}

	resp := coursePageJSON{
		Items:    make([]courseSummaryJSON, 0, len(page.Items)),
		Page:     page.Page,
		PageSize: page.PageSize,
		Total:    page.Total,
	}
	for _, c := range page.Items {
		resp.Items = append(resp.Items, courseSummaryJSON{
			ID:       c.ID,
			Title:    c.Title,
			Author:   userRef{ID: c.AuthorID, Name: c.AuthorName},
			Category: c.CategorySlug,
			Level:    c.Level,
			Language: c.Language,
			Price:    money{Amount: c.Price.AmountCents, Currency: c.Price.Currency},
			// Reviews (FR-LRN-11) are added later; until then no course has a rating.
			Rating:        rating{Average: nil, Count: 0},
			StudentsCount: c.StudentsCount,
			CoverURL:      h.cover(c.CoverObjectKey),
		})
	}
	httpserver.WriteJSON(w, http.StatusOK, resp)
}

// parseSearch reads q, page and page_size. A missing page or page_size takes the default.
func parseSearch(q url.Values) (domain.Search, []httpserver.FieldError) {
	var details []httpserver.FieldError
	page, ok := intParam(q, "page", domain.DefaultPage)
	if !ok {
		details = append(details, httpserver.FieldError{Field: "page", Code: fieldInvalidFormat})
	}
	pageSize, ok := intParam(q, "page_size", domain.DefaultPageSize)
	if !ok {
		details = append(details, httpserver.FieldError{Field: "page_size", Code: fieldInvalidFormat})
	}
	if len(details) > 0 {
		return domain.Search{}, details
	}

	search, problems := domain.NewSearch(q.Get("q"), page, pageSize)
	// The fields are listed in the order of the parameters in the contract.
	for _, field := range []string{"q", "page", "page_size"} {
		switch problems[field] {
		case domain.ProblemTooLong:
			details = append(details, httpserver.FieldError{Field: field, Code: fieldTooLong})
		case domain.ProblemOutOfRange:
			details = append(details, httpserver.FieldError{Field: field, Code: fieldOutOfRange})
		}
	}
	return search, details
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

func (h *Handler) internalError(w http.ResponseWriter, r *http.Request, err error) {
	h.logger.Error("catalog request failed", "path", r.URL.Path, "error", err)
	httpserver.WriteError(w, http.StatusInternalServerError, httpserver.CodeInternalError,
		"Internal server error.")
}
