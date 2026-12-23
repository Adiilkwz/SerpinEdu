// Package catalog is the public API of the catalog module: course categories and the
// search in published courses (FR-CAT-01, FR-CAT-02; architecture section 6). Other code
// uses only this package (ADR-0008).
package catalog

import (
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	cataloghttp "github.com/Adiilkwz/SerpinEdu/backend/internal/catalog/internal/adapter/http"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/catalog/internal/adapter/postgres"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/catalog/internal/usecase"
)

// CoverURLFunc returns the address of a cover image that the browser can open
// (ADR-0010), or "" if there is none.
type CoverURLFunc = cataloghttp.CoverURLFunc

// Module is the catalog module.
type Module struct {
	handler *cataloghttp.Handler
}

// New creates the catalog module. coverURL builds the cover addresses of the courses.
func New(pool *pgxpool.Pool, coverURL CoverURLFunc, logger *slog.Logger) *Module {
	repo := postgres.New(pool)
	uc := usecase.New(repo, repo)
	return &Module{handler: cataloghttp.NewHandler(uc, coverURL, logger)}
}

// ListCategoriesHandler handles GET /categories (listCategories).
func (m *Module) ListCategoriesHandler() http.HandlerFunc {
	return m.handler.ListCategories
}

// ListCoursesHandler handles GET /courses (listCourses).
func (m *Module) ListCoursesHandler() http.HandlerFunc {
	return m.handler.ListCourses
}
