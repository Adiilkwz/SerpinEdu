// Package enrollment is the public API of the enrollment module: enrolment in courses and
// access to them (FR-LRN-01, FR-ACC-02; architecture section 6). Other code uses only this
// package (ADR-0008).
package enrollment

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/catalog"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/course"
	enrollmenthttp "github.com/Adiilkwz/SerpinEdu/backend/internal/enrollment/internal/adapter/http"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/enrollment/internal/adapter/postgres"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/enrollment/internal/domain"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/enrollment/internal/usecase"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/database"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/user"
)

// Students counts the students of a course and tells when a user enrolled, for the course
// page (FR-CAT-05). It is created before the course module, which needs it, while enrolment
// needs the course module.
type Students struct {
	repo *postgres.Repository
}

// NewStudents creates the counter.
func NewStudents(db database.DB) *Students {
	return &Students{repo: postgres.New(db)}
}

// CountStudents returns the number of students enrolled in a course.
func (s *Students) CountStudents(ctx context.Context, courseID string) (int, error) {
	return s.repo.CountStudents(ctx, courseID)
}

// EnrolledAt returns when a user enrolled in a course; ok is false if they did not.
func (s *Students) EnrolledAt(ctx context.Context, userID, courseID string) (time.Time, bool, error) {
	return s.repo.EnrolledAt(ctx, userID, courseID)
}

// CurrentUserFunc returns the ID of the user who sent a request.
type CurrentUserFunc = enrollmenthttp.CurrentUserFunc

// CoverURLFunc returns the public address of a cover in the object storage.
type CoverURLFunc = enrollmenthttp.CoverURLFunc

// Progress returns which of the course lessons a student has completed and the percentage
// (learning.Completions). It is a port, because the learning module uses this one.
type Progress interface {
	LessonProgress(ctx context.Context, studentID string, lessonIDs []string) (completed []string, percent int, err error)
}

// Deps are what the enrollment module needs from the composition root (cmd/api).
type Deps struct {
	DB          database.DB
	Courses     *course.Module
	Catalog     *catalog.Module
	Users       *user.Module
	Progress    Progress
	CurrentUser CurrentUserFunc
	CoverURL    CoverURLFunc // may be nil
	Logger      *slog.Logger
}

// Module is the enrollment module.
type Module struct {
	handler *enrollmenthttp.Handler
	repo    *postgres.Repository
}

// New creates the enrollment module.
func New(d Deps) *Module {
	repo := postgres.New(d.DB)
	uc := usecase.New(courses{d.Courses}, users{d.Users}, repo, cards{d.Catalog},
		progress{courses: d.Courses, completions: d.Progress})
	return &Module{handler: enrollmenthttp.NewHandler(uc, d.CurrentUser, d.CoverURL, d.Logger), repo: repo}
}

// IsEnrolled reports whether a user is enrolled in a course. The learning module uses it
// for access to lessons (FR-LRN-03, architecture section 8.1). Inside
// database.Transactor.WithinTx it reads in that transaction.
func (m *Module) IsEnrolled(ctx context.Context, userID, courseID string) (bool, error) {
	return m.repo.IsEnrolled(ctx, userID, courseID)
}

// EnrollHandler handles POST /courses/{course_id}/enrollment (enrollInCourse).
func (m *Module) EnrollHandler() http.HandlerFunc {
	return m.handler.Enroll
}

// MyEnrollmentsHandler handles GET /me/enrollments (listMyEnrollments).
func (m *Module) MyEnrollmentsHandler() http.HandlerFunc {
	return m.handler.ListMyEnrollments
}

// cards adapts the public API of the catalog module to the port of the use cases.
type cards struct {
	m *catalog.Module
}

func (c cards) CourseCards(ctx context.Context, courseIDs []string) (map[string]domain.CourseCard, error) {
	summaries, err := c.m.CourseSummaries(ctx, courseIDs)
	if err != nil {
		return nil, err
	}
	out := make(map[string]domain.CourseCard, len(summaries))
	for id, s := range summaries {
		out[id] = domain.CourseCard{
			ID: s.ID, Title: s.Title, AuthorID: s.AuthorID, AuthorName: s.AuthorName,
			CategorySlug: s.CategorySlug, Level: s.Level, Language: s.Language,
			PriceCents: s.Price.AmountCents, Currency: s.Price.Currency,
			CoverObjectKey: s.CoverObjectKey, StudentsCount: s.StudentsCount,
		}
	}
	return out, nil
}

// progress counts the progress in a course from its lessons (module course) and the
// completed ones (module learning).
type progress struct {
	courses     *course.Module
	completions Progress
}

func (p progress) CourseProgress(ctx context.Context, studentID, courseID string) (domain.Progress, error) {
	lessonIDs, err := p.courses.LessonIDs(ctx, courseID)
	if err != nil {
		return domain.Progress{}, err
	}
	done, percent, err := p.completions.LessonProgress(ctx, studentID, lessonIDs)
	if err != nil {
		return domain.Progress{}, err
	}
	return domain.Progress{Completed: len(done), Total: len(lessonIDs), Percent: percent}, nil
}

// courses adapts the public API of the course module to the port of the use cases.
type courses struct {
	m *course.Module
}

func (c courses) PublishedPrice(ctx context.Context, courseID string) (int, error) {
	price, err := c.m.PublishedPrice(ctx, courseID)
	if errors.Is(err, course.ErrNotFound) {
		return 0, domain.ErrNotFound
	}
	return price, err
}

// users adapts the public API of the user module to the port of the use cases.
type users struct {
	m *user.Module
}

func (u users) EmailConfirmed(ctx context.Context, userID string) (bool, error) {
	account, err := u.m.ByID(ctx, userID)
	if err != nil {
		return false, err
	}
	return account.EmailConfirmed, nil
}
