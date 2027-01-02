// Command api runs the REST API of SerpinEdu. It is the composition root of the API:
// it reads the configuration, opens the database and registers the routes of the modules
// (ADR-0008).
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/auth"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/catalog"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/course"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/enrollment"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/learning"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/moderation"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/config"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/database"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/httpserver"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/storage"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/user"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("program", "api")
	slog.SetDefault(logger)

	if err := run(logger); err != nil {
		logger.Error("api stopped with an error", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	pool, err := database.Open(ctx, cfg.Postgres)
	if err != nil {
		return err
	}
	defer pool.Close()
	logger.Info("connected to the database", "host", cfg.Postgres.Host, "db", cfg.Postgres.DB)

	files, err := storage.New(cfg.S3)
	if err != nil {
		return err
	}
	if err := ensureBucket(ctx, files, logger); err != nil {
		return err
	}

	return httpserver.NewServer(cfg.App.Port, newRouter(cfg, pool, files, logger), logger).Run(ctx)
}

func newRouter(cfg config.Config, pool *pgxpool.Pool, files *storage.Client, logger *slog.Logger) *httpserver.Router {
	users := user.New(pool, logger)
	sessions := auth.New(auth.Deps{
		JWT:          cfg.JWT,
		DB:           pool,
		Tx:           database.NewTransactor(pool),
		Users:        users,
		SecureCookie: cfg.App.Env == config.EnvProduction,
		Logger:       logger,
	})

	router := httpserver.NewRouter(sessions)
	router.HandleFunc(http.MethodGet, "/health", httpserver.Public(), httpserver.HealthHandler(pool, logger))

	router.HandleFunc(http.MethodPost, "/auth/register", httpserver.Public(), sessions.RegisterHandler())
	router.HandleFunc(http.MethodPost, "/auth/confirm-email", httpserver.Public(), sessions.ConfirmEmailHandler())
	router.HandleFunc(http.MethodPost, "/auth/confirm-email/resend",
		httpserver.Roles(user.RoleStudent, user.RoleAuthor, user.RoleAdministrator), sessions.ResendConfirmationHandler())
	// Refresh and logout check the refresh token cookie themselves.
	router.HandleFunc(http.MethodPost, "/auth/login", httpserver.Public(), sessions.LogInHandler())
	router.HandleFunc(http.MethodPost, "/auth/refresh", httpserver.Public(), sessions.RefreshHandler())
	router.HandleFunc(http.MethodPost, "/auth/logout", httpserver.Public(), sessions.LogOutHandler())

	router.HandleFunc(http.MethodGet, "/me",
		httpserver.Roles(user.RoleStudent, user.RoleAuthor, user.RoleAdministrator), users.CurrentUserHandler())

	// Covers are public objects of the storage, so their addresses are stable (ADR-0011).
	catalogModule := catalog.New(pool, files.PublicURL, logger)
	router.HandleFunc(http.MethodGet, "/categories", httpserver.Public(), catalogModule.ListCategoriesHandler())
	router.HandleFunc(http.MethodGet, "/courses", httpserver.Public(), catalogModule.ListCoursesHandler())

	tx := database.NewTransactor(pool)
	// Small readers of the enrollment and learning tables are created first: the course
	// module needs them for the course page, while those modules need the course module.
	students := enrollment.NewStudents(pool)
	completions := learning.NewCompletions(pool)
	courseModule := course.New(course.Deps{
		Pool:        pool,
		Tx:          tx,
		Categories:  catalogModule,
		Comments:    moderation.NewComments(pool),
		CurrentUser: httpserver.CurrentUserID,
		Files:       files,
		Users:       users,
		Students:    students,
		Enrollments: students,
		Progress:    completions,
		CoverURL:    files.PublicURL,
		Logger:      logger,
	})
	// The page is open to guests; an enrolled user also gets their progress.
	router.HandleFunc(http.MethodGet, "/courses/{course_id}", httpserver.OptionalUser(), courseModule.Pages.GetCourse)

	enrollmentModule := enrollment.New(enrollment.Deps{
		DB:          pool,
		Courses:     courseModule,
		Catalog:     catalogModule,
		Users:       users,
		Progress:    completions,
		CurrentUser: httpserver.CurrentUserID,
		CoverURL:    files.PublicURL,
		Logger:      logger,
	})
	router.HandleFunc(http.MethodPost, "/courses/{course_id}/enrollment",
		httpserver.Roles(user.RoleStudent, user.RoleAuthor), enrollmentModule.EnrollHandler())
	router.HandleFunc(http.MethodGet, "/me/enrollments",
		httpserver.Roles(user.RoleStudent, user.RoleAuthor), enrollmentModule.MyEnrollmentsHandler())

	learningModule := learning.New(learning.Deps{
		DB:          pool,
		Tx:          tx,
		Courses:     courseModule,
		Enrollments: enrollmentModule,
		CurrentUser: currentUserAndRole,
		Logger:      logger,
	})
	router.HandleFunc(http.MethodGet, "/lessons/{lesson_id}",
		httpserver.Roles(user.RoleStudent, user.RoleAuthor, user.RoleAdministrator), learningModule.GetLessonHandler())
	router.HandleFunc(http.MethodPost, "/lessons/{lesson_id}/complete",
		httpserver.Roles(user.RoleStudent, user.RoleAuthor), learningModule.CompleteLessonHandler())

	authoring := courseModule.Authoring
	author := httpserver.Roles(user.RoleAuthor)
	router.HandleFunc(http.MethodPost, "/author/courses", author, authoring.CreateCourse)
	router.HandleFunc(http.MethodGet, "/author/courses/{course_id}", author, authoring.GetCourse)
	router.HandleFunc(http.MethodPatch, "/author/courses/{course_id}", author, authoring.UpdateCourse)
	router.HandleFunc(http.MethodPut, "/author/courses/{course_id}/cover", author, authoring.UploadCover)
	router.HandleFunc(http.MethodPost, "/author/courses/{course_id}/modules", author, authoring.CreateModule)
	router.HandleFunc(http.MethodPut, "/author/courses/{course_id}/structure", author, authoring.ReorderStructure)
	router.HandleFunc(http.MethodPost, "/author/courses/{course_id}/submit", author, authoring.SubmitCourse)
	router.HandleFunc(http.MethodPatch, "/author/modules/{module_id}", author, authoring.UpdateModule)
	router.HandleFunc(http.MethodDelete, "/author/modules/{module_id}", author, authoring.DeleteModule)
	router.HandleFunc(http.MethodPost, "/author/modules/{module_id}/lessons", author, authoring.CreateLesson)
	router.HandleFunc(http.MethodPatch, "/author/lessons/{lesson_id}", author, authoring.UpdateLesson)
	router.HandleFunc(http.MethodDelete, "/author/lessons/{lesson_id}", author, authoring.DeleteLesson)

	moderationModule := moderation.New(moderation.Deps{
		DB:          pool,
		Tx:          tx,
		Courses:     courseModule,
		Users:       users,
		CurrentUser: httpserver.CurrentUserID,
		Logger:      logger,
	})
	administrator := httpserver.Roles(user.RoleAdministrator)
	router.HandleFunc(http.MethodGet, "/admin/courses", administrator, moderationModule.ListCoursesHandler())
	router.HandleFunc(http.MethodGet, "/admin/courses/{course_id}", administrator, courseModule.Review.GetCourse)
	router.HandleFunc(http.MethodPost, "/admin/courses/{course_id}/moderation", administrator,
		moderationModule.ModerateHandler())

	return router
}

// currentUserAndRole returns the user of the request and their role from the access token.
func currentUserAndRole(r *http.Request) (userID, role string, ok bool) {
	p, ok := httpserver.PrincipalFrom(r.Context())
	return p.UserID, p.Role, ok
}

// Waiting for the object storage at start-up: Docker Compose starts it together with the API.
const (
	storageWait     = 60 * time.Second
	storageInterval = 2 * time.Second
)

// ensureBucket creates the bucket and its policy, and waits while the storage is starting.
func ensureBucket(ctx context.Context, files *storage.Client, logger *slog.Logger) error {
	deadline := time.Now().Add(storageWait)
	for {
		err := files.EnsureBucket(ctx)
		if err == nil {
			logger.Info("object storage is ready")
			return nil
		}
		if time.Now().After(deadline) {
			return err
		}
		logger.Warn("object storage is not ready yet", "error", err)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(storageInterval):
		}
	}
}
