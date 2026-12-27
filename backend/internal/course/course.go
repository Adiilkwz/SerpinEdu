// Package course is the public API of the course module: courses, their modules and
// lessons, and the course builder of authors (FR-AUT-02 – FR-AUT-04, FR-AUT-07;
// architecture section 6). Other code uses only this package (ADR-0008).
package course

import (
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"

	coursehttp "github.com/Adiilkwz/SerpinEdu/backend/internal/course/internal/adapter/http"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/course/internal/adapter/postgres"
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

// Deps are what the course module needs from the composition root (cmd/api).
type Deps struct {
	Pool        *pgxpool.Pool
	Tx          Transactor
	Categories  Categories
	Comments    ModerationComments // may be nil
	CurrentUser CurrentUserFunc
	Files       FileStorage
	CoverURL    CoverURLFunc // may be nil
	Logger      *slog.Logger
}

// Module is the course module.
type Module struct {
	// Authoring holds the handlers of the course builder (tag Authoring in the contract).
	Authoring *coursehttp.Handler
}

// New creates the course module.
func New(d Deps) *Module {
	repo := postgres.New(d.Pool)
	uc := usecase.NewAuthoring(d.Tx, repo, d.Categories, d.Comments)
	covers := usecase.NewCovers(d.Tx, repo, repo, d.Files, d.Logger)
	return &Module{Authoring: coursehttp.NewHandler(uc, covers, d.CurrentUser, d.CoverURL, d.Logger)}
}
