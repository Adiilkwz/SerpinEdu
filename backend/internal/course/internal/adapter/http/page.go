package http

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/course/internal/usecase"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/httpserver"
)

// PageUseCase returns the public page of a course.
type PageUseCase interface {
	CoursePage(ctx context.Context, courseID string) (usecase.CoursePage, error)
}

// PageHandler serves the public course page (tag Catalog in the contract). The access
// token is optional.
type PageHandler struct {
	uc       PageUseCase
	coverURL CoverURLFunc
	errors   *Handler // the error mapping of the course builder
}

// NewPageHandler creates the handler.
func NewPageHandler(uc PageUseCase, coverURL CoverURLFunc, logger *slog.Logger) *PageHandler {
	return &PageHandler{uc: uc, coverURL: coverURL, errors: &Handler{logger: logger}}
}

type syllabusLessonJSON struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Type  string `json:"type"`
}

type syllabusModuleJSON struct {
	ID      string               `json:"id"`
	Title   string               `json:"title"`
	Lessons []syllabusLessonJSON `json:"lessons"`
}

type ratingJSON struct {
	Average *float64 `json:"average"`
	Count   int      `json:"count"`
}

type userRefJSON struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type courseDetailsJSON struct {
	ID             string               `json:"id"`
	Title          string               `json:"title"`
	Description    *string              `json:"description"`
	Category       string               `json:"category"`
	Level          *string              `json:"level"`
	Language       *string              `json:"language"`
	TargetAudience *string              `json:"target_audience"`
	Price          *moneyJSON           `json:"price"`
	Rating         ratingJSON           `json:"rating"`
	StudentsCount  int                  `json:"students_count"`
	Author         userRefJSON          `json:"author"`
	CoverURL       *string              `json:"cover_url"`
	Modules        []syllabusModuleJSON `json:"modules"`
	// Enrollment is filled for an enrolled student by DIP-38; it is null until then.
	Enrollment *struct{} `json:"enrollment"`
}

// GetCourse handles GET /courses/{course_id} (getCourse, FR-CAT-05). Lesson contents are
// not part of the page; they are opened by the lesson endpoints.
func (h *PageHandler) GetCourse(w http.ResponseWriter, r *http.Request) {
	courseID := r.PathValue("course_id")
	if !uuidPattern.MatchString(courseID) {
		httpserver.WriteError(w, http.StatusNotFound, httpserver.CodeNotFound, "The requested resource was not found.")
		return
	}
	page, err := h.uc.CoursePage(r.Context(), courseID)
	if err != nil {
		h.errors.writeError(w, r, err)
		return
	}
	out := courseDetailsJSON{
		ID: page.ID, Title: page.Title, Description: page.Description, Category: page.CategorySlug,
		Level: page.Level, Language: page.Language, TargetAudience: page.TargetAudience,
		// Ratings come with reviews (FR-LRN-11).
		Rating:        ratingJSON{Average: nil, Count: 0},
		StudentsCount: page.StudentsCount,
		Author:        userRefJSON{ID: page.AuthorID, Name: page.AuthorName},
		Modules:       make([]syllabusModuleJSON, 0, len(page.Modules)),
	}
	if page.Price != nil {
		out.Price = &moneyJSON{Amount: page.Price.AmountCents, Currency: page.Price.Currency}
	}
	if page.CoverObjectKey != "" && h.coverURL != nil {
		if u := h.coverURL(page.CoverObjectKey); u != "" {
			out.CoverURL = &u
		}
	}
	for _, m := range page.Modules {
		sm := syllabusModuleJSON{ID: m.ID, Title: m.Title, Lessons: make([]syllabusLessonJSON, 0, len(m.Lessons))}
		for _, l := range m.Lessons {
			sm.Lessons = append(sm.Lessons, syllabusLessonJSON{ID: l.ID, Title: l.Title, Type: l.Type})
		}
		out.Modules = append(out.Modules, sm)
	}
	httpserver.WriteJSON(w, http.StatusOK, out)
}
