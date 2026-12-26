// Package postgres implements the repository of the course module with PostgreSQL
// (tables courses, course_modules and lessons, migration 000004).
package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/course/internal/domain"
)

// conn is what the queries need from a pool or a transaction.
type conn interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type txKey struct{}

// Repository stores courses, modules and lessons.
//
// The transaction is kept in the context, so the methods called inside WithinTx use it.
// This is local to the module until the shared transaction port of platform/database
// (DIP-36) is merged; then WithinTx and conn are replaced by it.
type Repository struct {
	pool *pgxpool.Pool
}

// New creates the repository.
func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) conn(ctx context.Context) conn {
	if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return tx
	}
	return r.pool
}

// WithinTx runs fn in a transaction. A nested call joins the outer transaction.
func (r *Repository) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return fn(ctx)
	}
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		return fn(context.WithValue(ctx, txKey{}, tx))
	})
}

// notFound turns "no rows" into domain.ErrNotFound.
func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	return err
}

// LockCourse returns the owner and the status of a course and locks its row.
func (r *Repository) LockCourse(ctx context.Context, courseID string) (domain.CourseHeader, error) {
	h := domain.CourseHeader{ID: courseID}
	err := r.conn(ctx).QueryRow(ctx,
		`SELECT author_id, status FROM courses WHERE id = $1 FOR UPDATE`, courseID).
		Scan(&h.AuthorID, &h.Status)
	if err != nil {
		return domain.CourseHeader{}, notFound(err)
	}
	return h, nil
}

// CourseOfModule returns the course of a module.
func (r *Repository) CourseOfModule(ctx context.Context, moduleID string) (string, error) {
	var id string
	err := r.conn(ctx).QueryRow(ctx, `SELECT course_id FROM course_modules WHERE id = $1`, moduleID).Scan(&id)
	return id, notFound(err)
}

// CourseOfLesson returns the course of a lesson.
func (r *Repository) CourseOfLesson(ctx context.Context, lessonID string) (string, error) {
	var id string
	err := r.conn(ctx).QueryRow(ctx, `
		SELECT m.course_id FROM lessons l JOIN course_modules m ON m.id = l.module_id
		WHERE l.id = $1`, lessonID).Scan(&id)
	return id, notFound(err)
}

// priceArgs returns the columns price_cents and currency; both are NULL without a price.
func priceArgs(p *domain.Price) (*int, *string) {
	if p == nil {
		return nil, nil
	}
	return &p.AmountCents, &p.Currency
}

// InsertCourse creates a draft course and returns its ID.
func (r *Repository) InsertCourse(ctx context.Context, authorID string, f domain.CourseFields) (string, error) {
	cents, currency := priceArgs(f.Price)
	var id string
	err := r.conn(ctx).QueryRow(ctx, `
		INSERT INTO courses (author_id, category_id, title, description, level, language,
		                     target_audience, price_cents, currency)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id`,
		authorID, f.CategoryID, f.Title, f.Description, f.Level, f.Language, f.TargetAudience,
		cents, currency).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("insert course: %w", err)
	}
	return id, nil
}

// UpdateCourseFields stores all fields of a course.
func (r *Repository) UpdateCourseFields(ctx context.Context, courseID string, f domain.CourseFields) error {
	cents, currency := priceArgs(f.Price)
	_, err := r.conn(ctx).Exec(ctx, `
		UPDATE courses
		SET category_id = $2, title = $3, description = $4, level = $5, language = $6,
		    target_audience = $7, price_cents = $8, currency = $9, updated_at = now()
		WHERE id = $1`,
		courseID, f.CategoryID, f.Title, f.Description, f.Level, f.Language, f.TargetAudience,
		cents, currency)
	if err != nil {
		return fmt.Errorf("update course: %w", err)
	}
	return nil
}

// TouchCourse sets updated_at of a course to now.
func (r *Repository) TouchCourse(ctx context.Context, courseID string) error {
	if _, err := r.conn(ctx).Exec(ctx, `UPDATE courses SET updated_at = now() WHERE id = $1`, courseID); err != nil {
		return fmt.Errorf("touch course: %w", err)
	}
	return nil
}

// LoadCourse returns a course with its modules and lessons in their order.
func (r *Repository) LoadCourse(ctx context.Context, courseID string) (domain.Course, error) {
	c := domain.Course{CourseHeader: domain.CourseHeader{ID: courseID}}
	var cents *int
	var currency, cover *string
	err := r.conn(ctx).QueryRow(ctx, `
		SELECT author_id, status, category_id, title, description, level, language,
		       target_audience, price_cents, currency, cover_object_key, created_at, updated_at
		FROM courses WHERE id = $1`, courseID).
		Scan(&c.AuthorID, &c.Status, &c.CategoryID, &c.Title, &c.Description, &c.Level,
			&c.Language, &c.TargetAudience, &cents, &currency, &cover, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return domain.Course{}, notFound(err)
	}
	if cents != nil && currency != nil {
		c.Price = &domain.Price{AmountCents: *cents, Currency: *currency}
	}
	if cover != nil {
		c.CoverObjectKey = *cover
	}

	rows, err := r.conn(ctx).Query(ctx, `
		SELECT m.id, m.title, l.id, l.title, l.type, l.video_url, l.text_content
		FROM course_modules m
		LEFT JOIN lessons l ON l.module_id = m.id
		WHERE m.course_id = $1
		ORDER BY m.position, l.position`, courseID)
	if err != nil {
		return domain.Course{}, fmt.Errorf("query structure: %w", err)
	}
	defer rows.Close()
	c.Modules = []domain.Module{}
	for rows.Next() {
		var moduleID, moduleTitle string
		var lessonID, lessonTitle, lessonType *string
		var l domain.Lesson
		if err := rows.Scan(&moduleID, &moduleTitle, &lessonID, &lessonTitle, &lessonType,
			&l.VideoURL, &l.TextContent); err != nil {
			return domain.Course{}, fmt.Errorf("read structure: %w", err)
		}
		if n := len(c.Modules); n == 0 || c.Modules[n-1].ID != moduleID {
			c.Modules = append(c.Modules, domain.Module{ID: moduleID, Title: moduleTitle, Lessons: []domain.Lesson{}})
		}
		if lessonID != nil {
			l.ID, l.Title, l.Type = *lessonID, *lessonTitle, *lessonType
			last := &c.Modules[len(c.Modules)-1]
			last.Lessons = append(last.Lessons, l)
		}
	}
	if err := rows.Err(); err != nil {
		return domain.Course{}, fmt.Errorf("read structure: %w", err)
	}
	return c, nil
}

// InsertModule adds a module after the last module of the course. The caller holds the
// lock of the course row, so two modules cannot get the same position.
func (r *Repository) InsertModule(ctx context.Context, courseID, title string) (domain.Module, error) {
	m := domain.Module{Title: title, Lessons: []domain.Lesson{}}
	err := r.conn(ctx).QueryRow(ctx, `
		INSERT INTO course_modules (course_id, title, position)
		SELECT $1, $2, coalesce(max(position), 0) + 1 FROM course_modules WHERE course_id = $1
		RETURNING id`, courseID, title).Scan(&m.ID)
	if err != nil {
		return domain.Module{}, fmt.Errorf("insert module: %w", err)
	}
	return m, nil
}

// UpdateModuleTitle renames a module and returns it with its lessons.
func (r *Repository) UpdateModuleTitle(ctx context.Context, moduleID, title string) (domain.Module, error) {
	var courseID string
	err := r.conn(ctx).QueryRow(ctx,
		`UPDATE course_modules SET title = $2 WHERE id = $1 RETURNING course_id`, moduleID, title).Scan(&courseID)
	if err != nil {
		return domain.Module{}, notFound(err)
	}
	course, err := r.LoadCourse(ctx, courseID)
	if err != nil {
		return domain.Module{}, err
	}
	for _, m := range course.Modules {
		if m.ID == moduleID {
			return m, nil
		}
	}
	return domain.Module{}, domain.ErrNotFound
}

// DeleteModule deletes a module; its lessons are deleted with it (ON DELETE CASCADE).
func (r *Repository) DeleteModule(ctx context.Context, moduleID string) error {
	tag, err := r.conn(ctx).Exec(ctx, `DELETE FROM course_modules WHERE id = $1`, moduleID)
	if err != nil {
		return fmt.Errorf("delete module: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// InsertLesson adds a lesson after the last lesson of the module. The caller holds the
// lock of the course row.
func (r *Repository) InsertLesson(ctx context.Context, moduleID string, l domain.Lesson) (domain.Lesson, error) {
	err := r.conn(ctx).QueryRow(ctx, `
		INSERT INTO lessons (module_id, title, type, position, video_url, text_content)
		SELECT $1, $2, $3, coalesce(max(position), 0) + 1, $4, $5 FROM lessons WHERE module_id = $1
		RETURNING id`, moduleID, l.Title, l.Type, l.VideoURL, l.TextContent).Scan(&l.ID)
	if err != nil {
		return domain.Lesson{}, fmt.Errorf("insert lesson: %w", err)
	}
	return l, nil
}

// LoadLesson returns a lesson.
func (r *Repository) LoadLesson(ctx context.Context, lessonID string) (domain.Lesson, error) {
	l := domain.Lesson{ID: lessonID}
	err := r.conn(ctx).QueryRow(ctx,
		`SELECT title, type, video_url, text_content FROM lessons WHERE id = $1`, lessonID).
		Scan(&l.Title, &l.Type, &l.VideoURL, &l.TextContent)
	if err != nil {
		return domain.Lesson{}, notFound(err)
	}
	return l, nil
}

// UpdateLesson stores the fields of a lesson.
func (r *Repository) UpdateLesson(ctx context.Context, lessonID string, l domain.Lesson) error {
	tag, err := r.conn(ctx).Exec(ctx, `
		UPDATE lessons SET title = $2, type = $3, video_url = $4, text_content = $5, updated_at = now()
		WHERE id = $1`, lessonID, l.Title, l.Type, l.VideoURL, l.TextContent)
	if err != nil {
		return fmt.Errorf("update lesson: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// DeleteLesson deletes a lesson.
func (r *Repository) DeleteLesson(ctx context.Context, lessonID string) error {
	tag, err := r.conn(ctx).Exec(ctx, `DELETE FROM lessons WHERE id = $1`, lessonID)
	if err != nil {
		return fmt.Errorf("delete lesson: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// SaveStructure stores the new positions of modules and lessons. The unique positions are
// checked at the end of the transaction (DEFERRABLE, migration 000004), so two items can
// swap places.
func (r *Repository) SaveStructure(ctx context.Context, courseID string, s domain.Structure) error {
	c := r.conn(ctx)
	if _, err := c.Exec(ctx,
		`SET CONSTRAINTS course_modules_course_id_position_key, lessons_module_id_position_key DEFERRED`); err != nil {
		return fmt.Errorf("defer position checks: %w", err)
	}
	for i, m := range s {
		if _, err := c.Exec(ctx,
			`UPDATE course_modules SET position = $3 WHERE id = $1 AND course_id = $2`, m.ID, courseID, i+1); err != nil {
			return fmt.Errorf("move module: %w", err)
		}
		for j, lessonID := range m.LessonIDs {
			if _, err := c.Exec(ctx,
				`UPDATE lessons SET module_id = $2, position = $3 WHERE id = $1`, lessonID, m.ID, j+1); err != nil {
				return fmt.Errorf("move lesson: %w", err)
			}
		}
	}
	return nil
}
