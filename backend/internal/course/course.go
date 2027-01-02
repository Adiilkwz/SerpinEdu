// Package course is the public API of the course module: courses, their modules and
// lessons, and the course builder of authors (FR-AUT-02 – FR-AUT-04, FR-AUT-07;
// architecture section 6). Other code uses only this package (ADR-0008).
package course

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"

	coursehttp "github.com/Adiilkwz/SerpinEdu/backend/internal/course/internal/adapter/http"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/course/internal/adapter/postgres"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/course/internal/domain"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/course/internal/usecase"
)

// Categories looks up course categories in the catalog module.
type Categories = usecase.Categories

// ModerationComments returns the latest moderation comment of a course.
type ModerationComments = usecase.ModerationComments

// CurrentUserFunc returns the ID of the user who sent a request.
type CurrentUserFunc = coursehttp.CurrentUserFunc

// CoverURLFunc returns the browser address of a cover image.
type CoverURLFunc = coursehttp.CoverURLFunc

// Transactor runs work of several modules in one transaction (database.Transactor).
type Transactor = usecase.Transactor

// FileStorage keeps files in the object storage (platform/storage).
type FileStorage = usecase.FileStorage

// Users returns the names of users (module user).
type Users = usecase.Users

// Students counts the students of a course (module enrollment).
type Students = usecase.Students

// Enrollments tells when a user enrolled in a course (module enrollment).
type Enrollments = usecase.Enrollments

// Progress returns the progress of a student in a course (module learning).
type Progress = usecase.Progress

// LessonContext is a lesson with its course and its neighbours (FR-LRN-03).
type LessonContext = usecase.LessonContext

// LessonRef names a lesson next to another one.
type LessonRef = usecase.LessonRef

// Lesson types.
const (
	LessonVideo = domain.LessonVideo
	LessonText  = domain.LessonText
	LessonTest  = domain.LessonTest
)

// PendingCourse is a course in the moderation queue.
type PendingCourse = usecase.PendingCourse

// Course statuses after a moderation decision.
const (
	StatusPublished = domain.StatusPublished
	StatusRejected  = domain.StatusRejected
)

// Errors of ApplyDecision.
var (
	ErrNotFound         = domain.ErrNotFound
	ErrNotPendingReview = domain.ErrNotPendingReview
)

// Deps are what the course module needs from the composition root (cmd/api).
type Deps struct {
	Pool        *pgxpool.Pool
	Tx          Transactor
	Categories  Categories
	Comments    ModerationComments // may be nil
	CurrentUser CurrentUserFunc
	Files       FileStorage
	Users       Users
	Students    Students     // may be nil
	Enrollments Enrollments  // may be nil, with Progress: then the course page has no enrolment
	Progress    Progress     // may be nil
	CoverURL    CoverURLFunc // may be nil
	Logger      *slog.Logger
}

// Module is the course module.
type Module struct {
	// Authoring holds the handlers of the course builder (tag Authoring in the contract).
	Authoring *coursehttp.Handler
	// Review holds the course page of the moderation (tag Moderation in the contract).
	Review *coursehttp.ReviewHandler
	// Pages holds the public course page (FR-CAT-05).
	Pages *coursehttp.PageHandler

	review *usecase.Review
	pages  *usecase.Pages
}

// New creates the course module.
func New(d Deps) *Module {
	repo := postgres.New(d.Pool)
	uc := usecase.NewAuthoring(d.Tx, repo, d.Categories, d.Comments)
	covers := usecase.NewCovers(d.Tx, repo, repo, d.Files, d.Logger)
	review := usecase.NewReview(uc)
	pages := usecase.NewPages(repo, usecase.PageDeps{Categories: d.Categories, Users: d.Users,
		Students: d.Students, Enrollments: d.Enrollments, Progress: d.Progress})
	return &Module{
		Authoring: coursehttp.NewHandler(uc, covers, d.CurrentUser, d.CoverURL, d.Logger),
		Review:    coursehttp.NewReviewHandler(review, d.CoverURL, d.Logger),
		Pages:     coursehttp.NewPageHandler(pages, d.CurrentUser, d.CoverURL, d.Logger),
		review:    review,
		pages:     pages,
	}
}

// PendingReview returns a page of the courses waiting for moderation, the one that changed
// longest ago first, and the number of all such courses (FR-ADM-01).
func (m *Module) PendingReview(ctx context.Context, offset, limit int) ([]PendingCourse, int, error) {
	return m.review.PendingReview(ctx, offset, limit)
}

// ApplyDecision publishes (approve) or rejects a course that is pending review and returns
// the new status. Call it inside database.Transactor.WithinTx: it locks the course row, so
// the decision and the status change are stored together. It returns ErrNotFound or
// ErrNotPendingReview.
func (m *Module) ApplyDecision(ctx context.Context, courseID string, approve bool) (string, error) {
	return m.review.ApplyDecision(ctx, courseID, approve)
}

// PublishedPrice returns the price in cents of a published course that is not hidden (0
// means free); any other course gives ErrNotFound (FR-LRN-01).
func (m *Module) PublishedPrice(ctx context.Context, courseID string) (int, error) {
	return m.pages.PublishedPrice(ctx, courseID)
}

// LessonContext returns a lesson with its course, its author and status, the lessons before
// and after it, and all lesson IDs of the course in their order; an unknown lesson gives
// ErrNotFound. The learning module uses it (FR-LRN-03, FR-LRN-07).
func (m *Module) LessonContext(ctx context.Context, lessonID string) (LessonContext, error) {
	return m.pages.LessonContext(ctx, lessonID)
}

// LessonIDs returns all lesson IDs of a course in their order; "My learning" uses them for
// the progress (FR-LRN-07, FR-LRN-12).
func (m *Module) LessonIDs(ctx context.Context, courseID string) ([]string, error) {
	return m.pages.LessonIDs(ctx, courseID)
}
