// Package usecase contains the use cases of the catalog and the ports they need (ADR-0008).
package usecase

import (
	"context"
	"fmt"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/catalog/internal/domain"
)

// CategoryRepository reads the categories (table categories, owned by the catalog).
type CategoryRepository interface {
	ListCategories(ctx context.Context) ([]domain.Category, error)
}

// CourseFinder searches published courses. It returns one page and the number of all
// matching courses.
type CourseFinder interface {
	SearchCourses(ctx context.Context, s domain.Search) ([]domain.CourseSummary, int, error)
}

// Catalog runs the use cases of the catalog.
type Catalog struct {
	categories CategoryRepository
	courses    CourseFinder
}

// New creates the catalog use cases.
func New(categories CategoryRepository, courses CourseFinder) *Catalog {
	return &Catalog{categories: categories, courses: courses}
}

// ListCategories returns all categories (used in the course form and in the catalog).
func (c *Catalog) ListCategories(ctx context.Context) ([]domain.Category, error) {
	cats, err := c.categories.ListCategories(ctx)
	if err != nil {
		return nil, fmt.Errorf("list categories: %w", err)
	}
	return cats, nil
}

// ListCourses returns one page of published courses that match the search
// (FR-CAT-01, FR-CAT-02).
func (c *Catalog) ListCourses(ctx context.Context, s domain.Search) (domain.CoursePage, error) {
	items, total, err := c.courses.SearchCourses(ctx, s)
	if err != nil {
		return domain.CoursePage{}, fmt.Errorf("search courses: %w", err)
	}
	return domain.CoursePage{Items: items, Page: s.Page, PageSize: s.PageSize, Total: total}, nil
}
