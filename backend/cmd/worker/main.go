// Command worker runs the background jobs of SerpinEdu from the job table in PostgreSQL
// (ADR-0006). This version only connects to the database and waits for a stop signal;
// processing of jobs is added by the tasks that create them (emails, PDF certificates).
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/config"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/database"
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

	logger.Info("worker started", "host", cfg.Postgres.Host, "db", cfg.Postgres.DB)
	<-ctx.Done()
	logger.Info("worker stopped")
	return nil
}
