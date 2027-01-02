// Package postgres implements the catalog ports with PostgreSQL. The catalog owns the table
// categories and reads the courses through the read-only view catalog_courses
// (migration 000011, architecture section 7).
package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/catalog/internal/domain"
)

// Repository reads categories and published courses.
type Repository struct {
	pool *pgxpool.Pool
}

// New creates the repository.
func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// ListCategories returns all categories ordered by their English name.
func (r *Repository) ListCategories(ctx context.Context) ([]domain.Category, error) {
	rows, err := r.pool.Query(ctx, `SELECT slug, name_en, name_ru FROM categories ORDER BY name_en, slug`)
	if err != nil {
		return nil, fmt.Errorf("query categories: %w", err)
	}
	cats, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Category, error) {
		var c domain.Category
		err := row.Scan(&c.Slug, &c.NameEN, &c.NameRU)
		return c, err
	})
	if err != nil {
		return nil, fmt.Errorf("read categories: %w", err)
	}
	return cats, nil
}

// CategoryID returns the ID of the category with the slug; ok is false if there is none.
func (r *Repository) CategoryID(ctx context.Context, slug string) (string, bool, error) {
	var id string
	err := r.pool.QueryRow(ctx, `SELECT id FROM categories WHERE slug = $1`, slug).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("query category: %w", err)
	}
	return id, true, nil
}

// CategorySlug returns the slug of the category with the ID.
func (r *Repository) CategorySlug(ctx context.Context, id string) (string, error) {
	var slug string
	if err := r.pool.QueryRow(ctx, `SELECT slug FROM categories WHERE id = $1`, id).Scan(&slug); err != nil {
		return "", fmt.Errorf("query category %s: %w", id, err)
	}
	return slug, nil
}

// searchSQL finds published courses whose title or description contains the keywords
// (FR-CAT-02). An empty pattern matches every course. The newest published courses come
// first; the id keeps the order stable between pages.
const searchSQL = `
SELECT id, title, author_id, author_name, category_slug, level, language,
       price_cents, currency, coalesce(cover_object_key, ''), students_count, published_at,
       count(*) OVER () AS total
FROM catalog_courses
WHERE $1 = '' OR title ILIKE $1 ESCAPE '\' OR description ILIKE $1 ESCAPE '\'
ORDER BY published_at DESC, id
LIMIT $2 OFFSET $3`

// SearchCourses returns one page of matching courses and the number of all of them.
func (r *Repository) SearchCourses(ctx context.Context, s domain.Search) ([]domain.CourseSummary, int, error) {
	rows, err := r.pool.Query(ctx, searchSQL, likePattern(s.Query), s.PageSize, s.Offset())
	if err != nil {
		return nil, 0, fmt.Errorf("query courses: %w", err)
	}
	total := 0
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.CourseSummary, error) {
		var c domain.CourseSummary
		err := row.Scan(&c.ID, &c.Title, &c.AuthorID, &c.AuthorName, &c.CategorySlug, &c.Level,
			&c.Language, &c.Price.AmountCents, &c.Price.Currency, &c.CoverObjectKey,
			&c.StudentsCount, &c.PublishedAt, &total)
		return c, err
	})
	if err != nil {
		return nil, 0, fmt.Errorf("read courses: %w", err)
	}
	if len(items) == 0 && s.Page > 1 {
		// A page after the last one has no rows to carry the total, so it is counted apart.
		if err := r.pool.QueryRow(ctx, countSQL, likePattern(s.Query)).Scan(&total); err != nil {
			return nil, 0, fmt.Errorf("count courses: %w", err)
		}
	}
	return items, total, nil
}

const countSQL = `
SELECT count(*) FROM catalog_courses
WHERE $1 = '' OR title ILIKE $1 ESCAPE '\' OR description ILIKE $1 ESCAPE '\'`

// likePattern turns keywords into an ILIKE pattern that matches them anywhere in the text.
// The characters % and _ in the keywords are searched literally.
func likePattern(query string) string {
	if query == "" {
		return ""
	}
	escaped := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(query)
	return "%" + escaped + "%"
}

// Summaries returns the catalog data of the courses with the IDs, by ID. A course that is
// not in the catalog (not published, or hidden) is left out.
func (r *Repository) Summaries(ctx context.Context, ids []string) (map[string]domain.CourseSummary, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, title, author_id, author_name, category_slug, level, language,
		       price_cents, currency, coalesce(cover_object_key, ''), students_count, published_at
		FROM catalog_courses
		WHERE id = ANY($1::uuid[])`, ids)
	if err != nil {
		return nil, fmt.Errorf("query courses: %w", err)
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.CourseSummary, error) {
		var c domain.CourseSummary
		err := row.Scan(&c.ID, &c.Title, &c.AuthorID, &c.AuthorName, &c.CategorySlug, &c.Level,
			&c.Language, &c.Price.AmountCents, &c.Price.Currency, &c.CoverObjectKey,
			&c.StudentsCount, &c.PublishedAt)
		return c, err
	})
	if err != nil {
		return nil, fmt.Errorf("read courses: %w", err)
	}
	out := make(map[string]domain.CourseSummary, len(items))
	for _, c := range items {
		out[c.ID] = c
	}
	return out, nil
}
