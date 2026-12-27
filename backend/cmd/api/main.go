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

	"github.com/Adiilkwz/SerpinEdu/backend/internal/catalog"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/course"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/config"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/database"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/httpserver"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/storage"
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

	router := httpserver.NewRouter()
	router.HandleFunc(http.MethodGet, "/health", httpserver.HealthHandler(pool, logger))

	// Covers are public objects of the storage, so their addresses are stable (ADR-0011).
	catalogModule := catalog.New(pool, files.PublicURL, logger)
	router.HandleFunc(http.MethodGet, "/categories", catalogModule.ListCategoriesHandler())
	router.HandleFunc(http.MethodGet, "/courses", catalogModule.ListCoursesHandler())

	courseModule := course.New(course.Deps{
		Pool:       pool,
		Tx:         database.NewTransactor(pool),
		Categories: catalogModule,
		// The access token check comes with DIP-36; until then the author endpoints answer
		// 401 unauthorized.
		CurrentUser: func(*http.Request) (string, bool) { return "", false },
		Files:       files,
		CoverURL:    files.PublicURL,
		Logger:      logger,
	})
	authoring := courseModule.Authoring
	router.HandleFunc(http.MethodPost, "/author/courses", authoring.CreateCourse)
	router.HandleFunc(http.MethodGet, "/author/courses/{course_id}", authoring.GetCourse)
	router.HandleFunc(http.MethodPatch, "/author/courses/{course_id}", authoring.UpdateCourse)
	router.HandleFunc(http.MethodPut, "/author/courses/{course_id}/cover", authoring.UploadCover)
	router.HandleFunc(http.MethodPost, "/author/courses/{course_id}/modules", authoring.CreateModule)
	router.HandleFunc(http.MethodPut, "/author/courses/{course_id}/structure", authoring.ReorderStructure)
	router.HandleFunc(http.MethodPatch, "/author/modules/{module_id}", authoring.UpdateModule)
	router.HandleFunc(http.MethodDelete, "/author/modules/{module_id}", authoring.DeleteModule)
	router.HandleFunc(http.MethodPost, "/author/modules/{module_id}/lessons", authoring.CreateLesson)
	router.HandleFunc(http.MethodPatch, "/author/lessons/{lesson_id}", authoring.UpdateLesson)
	router.HandleFunc(http.MethodDelete, "/author/lessons/{lesson_id}", authoring.DeleteLesson)

	return httpserver.NewServer(cfg.App.Port, router, logger).Run(ctx)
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
