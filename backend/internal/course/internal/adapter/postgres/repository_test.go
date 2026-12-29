package postgres

import (
	"context"
	"reflect"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/course/internal/domain"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/database"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/database/databasetest"
)

// newCourse creates an author and a draft course with two modules of two lessons each.
func newCourse(t *testing.T, pool *pgxpool.Pool) (*Repository, domain.Course) {
	t.Helper()
	ctx := context.Background()
	var authorID, categoryID string
	if err := pool.QueryRow(ctx, `
		INSERT INTO users (name, email, password_hash, role, interface_language, time_zone)
		VALUES ('Aliya Sarsen', 'author@example.com', 'x', 'author', 'en', 'UTC') RETURNING id`).
		Scan(&authorID); err != nil {
		t.Fatalf("insert author: %v", err)
	}
	if err := pool.QueryRow(ctx, `
		INSERT INTO categories (slug, name_en, name_ru) VALUES ('test-category', 'Test', 'Тест') RETURNING id`).
		Scan(&categoryID); err != nil {
		t.Fatalf("insert category: %v", err)
	}

	repo := New(pool)
	courseID, err := repo.InsertCourse(ctx, authorID, domain.CourseFields{Title: "Python", CategoryID: categoryID})
	if err != nil {
		t.Fatalf("insert course: %v", err)
	}
	for _, title := range []string{"Module 1", "Module 2"} {
		m, err := repo.InsertModule(ctx, courseID, title)
		if err != nil {
			t.Fatalf("insert module: %v", err)
		}
		for _, lesson := range []string{title + " lesson 1", title + " lesson 2"} {
			text := "Text"
			if _, err := repo.InsertLesson(ctx, m.ID, domain.Lesson{Title: lesson, Type: domain.LessonText, TextContent: &text}); err != nil {
				t.Fatalf("insert lesson: %v", err)
			}
		}
	}
	course, err := repo.LoadCourse(ctx, courseID)
	if err != nil {
		t.Fatalf("load course: %v", err)
	}
	return repo, course
}

func titles(c domain.Course) [][]string {
	var out [][]string
	for _, m := range c.Modules {
		row := []string{m.Title}
		for _, l := range m.Lessons {
			row = append(row, l.Title)
		}
		out = append(out, row)
	}
	return out
}

func TestFRAUT03_SaveStructureSwapsModulesAndMovesLessons(t *testing.T) {
	pool := databasetest.New(t)
	repo, course := newCourse(t, pool)
	m1, m2 := course.Modules[0], course.Modules[1]
	ctx := context.Background()

	// Module 2 comes first; the first lesson of module 1 moves to the end of module 2, and
	// the lessons of module 1 swap places. Positions are taken by other rows until the end
	// of the transaction, so this needs the deferred checks.
	s := domain.Structure{
		{ID: m2.ID, LessonIDs: []string{m2.Lessons[0].ID, m2.Lessons[1].ID, m1.Lessons[0].ID}},
		{ID: m1.ID, LessonIDs: []string{m1.Lessons[1].ID}},
	}
	err := database.NewTransactor(pool).WithinTx(ctx, func(ctx context.Context) error {
		return repo.SaveStructure(ctx, course.ID, s)
	})
	if err != nil {
		t.Fatalf("save structure: %v", err)
	}

	got, err := repo.LoadCourse(ctx, course.ID)
	if err != nil {
		t.Fatalf("load course: %v", err)
	}
	want := [][]string{
		{"Module 2", "Module 2 lesson 1", "Module 2 lesson 2", "Module 1 lesson 1"},
		{"Module 1", "Module 1 lesson 2"},
	}
	if g := titles(got); !reflect.DeepEqual(g, want) {
		t.Errorf("order %v, want %v", g, want)
	}
}

func TestFRAUT07_LockCourseSeesTheTransactionOfTheContext(t *testing.T) {
	pool := databasetest.New(t)
	repo, course := newCourse(t, pool)
	ctx := context.Background()

	err := database.NewTransactor(pool).WithinTx(ctx, func(ctx context.Context) error {
		h, err := repo.LockCourse(ctx, course.ID)
		if err != nil {
			return err
		}
		if h.Status != domain.StatusDraft || h.AuthorID != course.AuthorID {
			t.Errorf("header %+v", h)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("lock course: %v", err)
	}
	if _, err := repo.LockCourse(ctx, "00000000-0000-0000-0000-000000000000"); err != domain.ErrNotFound {
		t.Errorf("unknown course: %v, want ErrNotFound", err)
	}
}
