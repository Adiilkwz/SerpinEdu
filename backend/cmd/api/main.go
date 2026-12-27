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

	"github.com/Adiilkwz/SerpinEdu/backend/internal/catalog"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/course"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/config"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/database"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/httpserver"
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

	router := httpserver.NewRouter()
	router.HandleFunc(http.MethodGet, "/health", httpserver.HealthHandler(pool, logger))

	// Covers are uploaded with platform/storage, which is added later in DIP-37; until then
	// no course has a cover and cover_url is null.
	catalogModule := catalog.New(pool, nil, logger)
	router.HandleFunc(http.MethodGet, "/categories", catalogModule.ListCategoriesHandler())
	router.HandleFunc(http.MethodGet, "/courses", catalogModule.ListCoursesHandler())

	courseModule := course.New(course.Deps{
		Pool:       pool,
		Tx:         database.NewTransactor(pool),
		Categories: catalogModule,
		// The access token check comes with DIP-36; until then the author endpoints answer
		// 401 unauthorized.
		CurrentUser: func(*http.Request) (string, bool) { return "", false },
		Logger:      logger,
	})
	authoring := courseModule.Authoring
	router.HandleFunc(http.MethodPost, "/author/courses", authoring.CreateCourse)
	router.HandleFunc(http.MethodGet, "/author/courses/{course_id}", authoring.GetCourse)
	router.HandleFunc(http.MethodPatch, "/author/courses/{course_id}", authoring.UpdateCourse)
	router.HandleFunc(http.MethodPost, "/author/courses/{course_id}/modules", authoring.CreateModule)
	router.HandleFunc(http.MethodPut, "/author/courses/{course_id}/structure", authoring.ReorderStructure)
	router.HandleFunc(http.MethodPatch, "/author/modules/{module_id}", authoring.UpdateModule)
	router.HandleFunc(http.MethodDelete, "/author/modules/{module_id}", authoring.DeleteModule)
	router.HandleFunc(http.MethodPost, "/author/modules/{module_id}/lessons", authoring.CreateLesson)
	router.HandleFunc(http.MethodPatch, "/author/lessons/{lesson_id}", authoring.UpdateLesson)
	router.HandleFunc(http.MethodDelete, "/author/lessons/{lesson_id}", authoring.DeleteLesson)

	return httpserver.NewServer(cfg.App.Port, router, logger).Run(ctx)
}
