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

	return httpserver.NewServer(cfg.App.Port, router, logger).Run(ctx)
}
