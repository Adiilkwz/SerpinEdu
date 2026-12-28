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

	// Refresh and logout check the refresh token cookie themselves.
	router.HandleFunc(http.MethodPost, "/auth/login", httpserver.Public(), sessions.LogInHandler())
	router.HandleFunc(http.MethodPost, "/auth/refresh", httpserver.Public(), sessions.RefreshHandler())
	router.HandleFunc(http.MethodPost, "/auth/logout", httpserver.Public(), sessions.LogOutHandler())

	router.HandleFunc(http.MethodGet, "/me",
		httpserver.Roles(user.RoleStudent, user.RoleAuthor, user.RoleAdministrator), users.CurrentUserHandler())

	return router
}
