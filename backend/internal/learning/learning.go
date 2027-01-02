// Package learning is the public API of the learning module: opening lessons, lesson
// completion and course progress (FR-LRN-03, FR-LRN-05, FR-LRN-07; architecture sections 6
// and 8.1). Other code uses only this package (ADR-0008).
package learning

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/course"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/enrollment"
	learninghttp "github.com/Adiilkwz/SerpinEdu/backend/internal/learning/internal/adapter/http"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/learning/internal/adapter/postgres"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/learning/internal/domain"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/learning/internal/usecase"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/database"
)

// Completions gives the course progress of a student to other modules: the course page
// (FR-CAT-05) and "My learning" (FR-LRN-12). It needs only the table of this module, so it
// is created before the course module, which needs it.
type Completions struct {
	repo *postgres.Repository
}

// NewCompletions creates the progress reader.
func NewCompletions(db database.DB) *Completions {
	return &Completions{repo: postgres.New(db)}
}

// LessonProgress returns which of the course lessons the student has completed, in their
// order, and the progress as a whole percentage rounded down (FR-LRN-07). lessonIDs are all
// lessons of the course.
func (c *Completions) LessonProgress(ctx context.Context, studentID string, lessonIDs []string) ([]string, int, error) {
	done, err := c.repo.CompletedOf(ctx, studentID, lessonIDs)
	if err != nil {
		return nil, 0, err
	}
	return done, domain.Progress{Completed: len(done), Total: len(lessonIDs)}.Percent(), nil
}

// CurrentUserFunc returns the ID and the role of the user who sent a request.
type CurrentUserFunc = learninghttp.CurrentUserFunc

// Gamification awards XP for a completed lesson (module gamification, DIP-39).
type Gamification = usecase.Gamification

// Deps are what the learning module needs from the composition root (cmd/api).
type Deps struct {
	DB           database.DB
	Tx           usecase.Transactor
	Courses      *course.Module
	Enrollments  *enrollment.Module
	Gamification Gamification // may be nil until DIP-39
	CurrentUser  CurrentUserFunc
	Logger       *slog.Logger
}

// Module is the learning module.
type Module struct {
	handler *learninghttp.Handler
}

// New creates the learning module.
func New(d Deps) *Module {
	uc := usecase.New(d.Tx, courses{d.Courses}, d.Enrollments, postgres.New(d.DB), d.Gamification)
	return &Module{handler: learninghttp.NewHandler(uc, d.CurrentUser, d.Logger)}
}

// GetLessonHandler handles GET /lessons/{lesson_id} (getLesson).
func (m *Module) GetLessonHandler() http.HandlerFunc {
	return m.handler.GetLesson
}

// CompleteLessonHandler handles POST /lessons/{lesson_id}/complete (completeLesson).
func (m *Module) CompleteLessonHandler() http.HandlerFunc {
	return m.handler.CompleteLesson
}

// courses adapts the public API of the course module to the port of the use cases.
type courses struct {
	m *course.Module
}

func (c courses) LessonContext(ctx context.Context, lessonID string) (usecase.LessonInfo, error) {
	lc, err := c.m.LessonContext(ctx, lessonID)
	if errors.Is(err, course.ErrNotFound) {
		return usecase.LessonInfo{}, domain.ErrNotFound
	}
	if err != nil {
		return usecase.LessonInfo{}, err
	}
	ref := func(r *course.LessonRef) *usecase.LessonRef {
		if r == nil {
			return nil
		}
		return &usecase.LessonRef{ID: r.ID, Title: r.Title}
	}
	return usecase.LessonInfo{
		ID: lc.Lesson.ID, ModuleID: lc.ModuleID, CourseID: lc.CourseID, AuthorID: lc.AuthorID,
		Title: lc.Lesson.Title, Type: lc.Lesson.Type, VideoURL: lc.Lesson.VideoURL,
		TextContent: lc.Lesson.TextContent, Previous: ref(lc.Previous), Next: ref(lc.Next),
		LessonIDs: lc.LessonIDs,
	}, nil
}
