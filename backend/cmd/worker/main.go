// Command worker runs the background jobs of SerpinEdu from the job table in PostgreSQL
// (ADR-0006). Every module that creates jobs registers their handlers here.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/auth"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/config"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/database"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/mailer"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/queue"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/user"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("program", "worker")
	slog.SetDefault(logger)

	if err := run(logger); err != nil {
		logger.Error("worker stopped with an error", "error", err)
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

	worker := queue.NewWorker(pool, logger)
	auth.HandleJobs(worker, auth.JobDeps{
		DB:      pool,
		Tx:      database.NewTransactor(pool),
		Users:   user.New(pool, logger),
		Mailer:  mailer.New(cfg.SMTP),
		BaseURL: cfg.App.BaseURL,
	})

	logger.Info("worker started", "host", cfg.Postgres.Host, "db", cfg.Postgres.DB)
	worker.Run(ctx)
	logger.Info("worker stopped")
	return nil
}
