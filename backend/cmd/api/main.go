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

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/auth"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/config"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/database"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/httpserver"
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

	return httpserver.NewServer(cfg.App.Port, newRouter(cfg, pool, logger), logger).Run(ctx)
}

func newRouter(cfg config.Config, pool *pgxpool.Pool, logger *slog.Logger) *httpserver.Router {
	router := httpserver.NewRouter(auth.New(cfg.JWT))
	router.HandleFunc(http.MethodGet, "/health", httpserver.Public(), httpserver.HealthHandler(pool, logger))

	users := user.New(pool, logger)
	router.HandleFunc(http.MethodGet, "/me",
		httpserver.Roles(user.RoleStudent, user.RoleAuthor, user.RoleAdministrator), users.CurrentUserHandler())

	return router
}
