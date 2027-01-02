package queue

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/database"
)

const (
	pollInterval = 2 * time.Second
	jobTimeout   = 30 * time.Second
	// stuckAfter is much longer than jobTimeout: a job that is still running then belongs to
	// a worker that has crashed.
	stuckAfter = 10 * time.Minute
	firstRetry = 30 * time.Second
)

// Handler runs a job. A job can run more than once, for example when the worker stops
// before it saves the result.
type Handler func(ctx context.Context, payload json.RawMessage) error

type Worker struct {
	db       database.DB
	logger   *slog.Logger
	handlers map[string]Handler
	types    []string
}

func NewWorker(db database.DB, logger *slog.Logger) *Worker {
	return &Worker{db: db, logger: logger, handlers: map[string]Handler{}}
}

// Handle registers the handler of a job type. The worker leaves jobs of other types alone.
func (w *Worker) Handle(jobType string, h Handler) {
	w.handlers[jobType] = h
	w.types = append(w.types, jobType)
}

// Run processes jobs until ctx is cancelled. The job that is running then is finished first.
func (w *Worker) Run(ctx context.Context) {
	for ctx.Err() == nil {
		found, err := w.ProcessNext(ctx)
		if err != nil && ctx.Err() == nil {
			w.logger.Error("process a job", "error", err)
		}
		if found && err == nil {
			continue
		}
		select {
		case <-ctx.Done():
		case <-time.After(pollInterval):
		}
	}
}

type job struct {
	id          string
	jobType     string
	payload     json.RawMessage
	attempts    int
	maxAttempts int
}

// ProcessNext runs one job that is due. found is false if there is none. A failed job is
// not an error of ProcessNext: it is saved and tried again later.
func (w *Worker) ProcessNext(ctx context.Context) (found bool, err error) {
	j, err := w.claim(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("queue: take a job: %w", err)
	}

	ctx = context.WithoutCancel(ctx)
	log := w.logger.With("job_id", j.id, "job_type", j.jobType, "attempt", j.attempts)

	jobErr := errors.New("the worker stopped during the last attempt")
	if j.attempts <= j.maxAttempts {
		jobErr = w.run(ctx, j)
	}
	switch {
	case jobErr == nil:
		log.Info("job done")
		return true, w.finish(ctx, j, "done", 0, nil)
	case j.attempts >= j.maxAttempts:
		log.Error("job failed, no attempts left", "error", jobErr)
		return true, w.finish(ctx, j, "failed", 0, jobErr)
	default:
		retry := firstRetry << (j.attempts - 1)
		log.Warn("job failed, it will be tried again", "error", jobErr, "retry_in", retry.String())
		return true, w.finish(ctx, j, "pending", retry, jobErr)
	}
}

// claim takes a job in one statement. SKIP LOCKED lets several workers run side by side
// without taking the same job.
func (w *Worker) claim(ctx context.Context) (job, error) {
	var j job
	err := w.db.QueryRow(ctx, `
		UPDATE jobs
		SET status = 'running', attempts = attempts + 1, updated_at = now()
		WHERE id = (
			SELECT id FROM jobs
			WHERE type = ANY($1)
			  AND (status = 'pending' AND run_at <= now()
			       OR status = 'running' AND updated_at < now() - make_interval(secs => $2))
			ORDER BY run_at
			LIMIT 1
			FOR UPDATE SKIP LOCKED)
		RETURNING id, type, payload, attempts, max_attempts`, w.types, stuckAfter.Seconds()).
		Scan(&j.id, &j.jobType, &j.payload, &j.attempts, &j.maxAttempts)
	return j, err
}

func (w *Worker) run(ctx context.Context, j job) (err error) {
	ctx, cancel := context.WithTimeout(ctx, jobTimeout)
	defer cancel()
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("panic: %v", p)
		}
	}()
	return w.handlers[j.jobType](ctx, j.payload)
}

func (w *Worker) finish(ctx context.Context, j job, status string, retry time.Duration, jobErr error) error {
	var lastError *string
	if jobErr != nil {
		s := jobErr.Error()
		lastError = &s
	}
	_, err := w.db.Exec(ctx, `
		UPDATE jobs
		SET status = $3, run_at = now() + make_interval(secs => $4), last_error = $5, updated_at = now()
		WHERE id = $1 AND status = 'running' AND attempts = $2`,
		j.id, j.attempts, status, retry.Seconds(), lastError)
	if err != nil {
		return fmt.Errorf("queue: save the result of a job: %w", err)
	}
	return nil
}
