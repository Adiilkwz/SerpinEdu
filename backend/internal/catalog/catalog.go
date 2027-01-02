// Package catalog is the public API of the catalog module: course categories and the
// search in published courses (FR-CAT-01, FR-CAT-02; architecture section 6). Other code
// uses only this package (ADR-0008).
package catalog

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	cataloghttp "github.com/Adiilkwz/SerpinEdu/backend/internal/catalog/internal/adapter/http"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/catalog/internal/adapter/postgres"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/catalog/internal/domain"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/catalog/internal/usecase"
)

// CoverURLFunc returns the address of a cover image that the browser can open
// (ADR-0010), or "" if there is none.
type CoverURLFunc = cataloghttp.CoverURLFunc

// CourseSummary is a course as the catalog lists it (CourseSummary in the contract).
type CourseSummary = domain.CourseSummary

// Module is the catalog module.
type Module struct {
	handler *cataloghttp.Handler
	repo    *postgres.Repository
}

// New creates the catalog module. coverURL builds the cover addresses of the courses.
func New(pool *pgxpool.Pool, coverURL CoverURLFunc, logger *slog.Logger) *Module {
	repo := postgres.New(pool)
	uc := usecase.New(repo, repo)
	return &Module{handler: cataloghttp.NewHandler(uc, coverURL, logger), repo: repo}
}

// CategoryID returns the ID of the category with the slug; ok is false if there is none.
// The course module uses it to store the category of a course.
func (m *Module) CategoryID(ctx context.Context, slug string) (id string, ok bool, err error) {
	return m.repo.CategoryID(ctx, slug)
}

// CategorySlug returns the slug of the category with the ID.
func (m *Module) CategorySlug(ctx context.Context, id string) (string, error) {
	return m.repo.CategorySlug(ctx, id)
}

// ListCategoriesHandler handles GET /categories (listCategories).
func (m *Module) ListCategoriesHandler() http.HandlerFunc {
	return m.handler.ListCategories
}

// ListCoursesHandler handles GET /courses (listCourses).
func (m *Module) ListCoursesHandler() http.HandlerFunc {
	return m.handler.ListCourses
}

// CourseSummaries returns the catalog data of the courses with the IDs, by ID; a course
// that is not in the catalog is left out. "My learning" (FR-LRN-12) shows the courses with
// the same fields as the catalog.
func (m *Module) CourseSummaries(ctx context.Context, ids []string) (map[string]CourseSummary, error) {
	return m.repo.Summaries(ctx, ids)
}
