package queue_test

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/database"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/database/databasetest"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/queue"
)

var ctx = context.Background()

type payload struct {
	ID string `json:"id"`
}

func newWorker(pool *pgxpool.Pool, h queue.Handler) *queue.Worker {
	w := queue.NewWorker(pool, slog.New(slog.DiscardHandler))
	w.Handle("test", h)
	return w
}

func enqueue(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	if err := queue.Enqueue(ctx, pool, "test", payload{ID: "1"}); err != nil {
		t.Fatalf("Enqueue: %v", err)
	}
}

func process(t *testing.T, w *queue.Worker, want bool) {
	t.Helper()
	found, err := w.ProcessNext(ctx)
	if err != nil {
		t.Fatalf("ProcessNext: %v", err)
	}
	if found != want {
		t.Fatalf("job found: %v, want %v", found, want)
	}
}

type row struct {
	status    string
	attempts  int
	lastError *string
	delay     float64
}

func readJob(t *testing.T, pool *pgxpool.Pool) row {
	t.Helper()
	var r row
	err := pool.QueryRow(ctx, `SELECT status, attempts, last_error, extract(epoch FROM run_at - updated_at)::float8 FROM jobs`).
		Scan(&r.status, &r.attempts, &r.lastError, &r.delay)
	if err != nil {
		t.Fatalf("read the job: %v", err)
	}
	return r
}

func exec(t *testing.T, pool *pgxpool.Pool, sql string) {
	t.Helper()
	if _, err := pool.Exec(ctx, sql); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

func TestJobRunsOnce(t *testing.T) {
	pool := databasetest.New(t)
	var got payload
	w := newWorker(pool, func(_ context.Context, data json.RawMessage) error { return json.Unmarshal(data, &got) })
	enqueue(t, pool)

	process(t, w, true)
	process(t, w, false)
	if got.ID != "1" {
		t.Errorf("payload %+v", got)
	}
	if r := readJob(t, pool); r.status != "done" || r.attempts != 1 || r.lastError != nil {
		t.Errorf("job %+v", r)
	}
}

func TestJobOfRolledBackTransactionDoesNotExist(t *testing.T) {
	pool := databasetest.New(t)
	errFailed := errors.New("failed")
	err := database.NewTransactor(pool).WithinTx(ctx, func(ctx context.Context) error {
		if err := queue.Enqueue(ctx, pool, "test", payload{}); err != nil {
			return err
		}
		return errFailed
	})
	if !errors.Is(err, errFailed) {
		t.Fatalf("WithinTx: %v", err)
	}
	process(t, newWorker(pool, func(context.Context, json.RawMessage) error { return nil }), false)
}

func TestFailedJobIsRetriedWithGrowingPauses(t *testing.T) {
	for name, handler := range map[string]queue.Handler{
		"error": func(context.Context, json.RawMessage) error { return errors.New("mail server is down") },
		"panic": func(context.Context, json.RawMessage) error { panic("mail server is down") },
	} {
		t.Run(name, func(t *testing.T) {
			pool := databasetest.New(t)
			w := newWorker(pool, handler)
			enqueue(t, pool)

			for attempt, pause := range []float64{30, 60, 120, 240} {
				process(t, w, true)
				r := readJob(t, pool)
				if r.status != "pending" || r.attempts != attempt+1 || r.delay != pause || r.lastError == nil {
					t.Fatalf("after attempt %d: %+v, want a retry in %v s", attempt+1, r, pause)
				}
				process(t, w, false)
				exec(t, pool, "UPDATE jobs SET run_at = now()")
			}
			process(t, w, true)
			if r := readJob(t, pool); r.status != "failed" || r.attempts != 5 || r.lastError == nil {
				t.Errorf("after the last attempt: %+v", r)
			}
			process(t, w, false)
		})
	}
}

func TestJobOfCrashedWorkerIsTakenAgain(t *testing.T) {
	pool := databasetest.New(t)
	runs := 0
	w := newWorker(pool, func(context.Context, json.RawMessage) error { runs++; return nil })
	enqueue(t, pool)

	exec(t, pool, "UPDATE jobs SET status = 'running', attempts = 1, updated_at = now() - interval '9 minutes'")
	process(t, w, false)
	exec(t, pool, "UPDATE jobs SET updated_at = now() - interval '11 minutes'")
	process(t, w, true)
	if r := readJob(t, pool); runs != 1 || r.status != "done" || r.attempts != 2 {
		t.Errorf("runs %d, job %+v", runs, r)
	}

	exec(t, pool, "UPDATE jobs SET status = 'running', attempts = 5, updated_at = now() - interval '11 minutes'")
	process(t, w, true)
	if r := readJob(t, pool); runs != 1 || r.status != "failed" {
		t.Errorf("a job that stopped the worker five times: runs %d, job %+v", runs, r)
	}
}

func TestWorkerLeavesUnknownTypesAlone(t *testing.T) {
	pool := databasetest.New(t)
	if err := queue.Enqueue(ctx, pool, "other", payload{}); err != nil {
		t.Fatalf("Enqueue: %v", err)
	}
	process(t, newWorker(pool, nil), false)
}

func TestParallelWorkersDoNotTakeOneJobTwice(t *testing.T) {
	pool := databasetest.New(t)
	const jobs = 20
	for range jobs {
		enqueue(t, pool)
	}
	var runs atomic.Int32
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			w := newWorker(pool, func(context.Context, json.RawMessage) error { runs.Add(1); return nil })
			for {
				found, err := w.ProcessNext(ctx)
				if err != nil {
					t.Errorf("ProcessNext: %v", err)
				}
				if !found {
					return
				}
			}
		})
	}
	wg.Wait()
	if runs.Load() != jobs {
		t.Errorf("%d runs of %d jobs", runs.Load(), jobs)
	}
}

func TestRunStopsWithContext(t *testing.T) {
	pool := databasetest.New(t)
	runCtx, cancel := context.WithCancel(ctx)
	w := newWorker(pool, func(jobCtx context.Context, _ json.RawMessage) error {
		cancel()
		return jobCtx.Err()
	})
	enqueue(t, pool)

	stopped := make(chan struct{})
	go func() { w.Run(runCtx); close(stopped) }()
	select {
	case <-stopped:
	case <-time.After(10 * time.Second):
		t.Fatal("the worker did not stop")
	}
	if r := readJob(t, pool); r.status != "done" {
		t.Errorf("the running job was not finished: %+v", r)
	}
}

func TestEnqueueAtMostEvery(t *testing.T) {
	pool := databasetest.New(t)
	tx := database.NewTransactor(pool)
	add := func(id string) (wait time.Duration) {
		err := tx.WithinTx(ctx, func(ctx context.Context) (err error) {
			wait, err = queue.EnqueueAtMostEvery(ctx, pool, time.Minute, "test", payload{ID: id})
			return err
		})
		if err != nil {
			t.Errorf("EnqueueAtMostEvery: %v", err)
		}
		return wait
	}

	var added atomic.Int32
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if add("1") == 0 {
				added.Add(1)
			}
		})
	}
	wg.Wait()
	if added.Load() != 1 {
		t.Errorf("%d of 8 parallel calls added the job, want 1", added.Load())
	}
	if wait := add("1"); wait <= 50*time.Second || wait > time.Minute {
		t.Errorf("time to wait %v", wait)
	}
	if wait := add("2"); wait != 0 {
		t.Errorf("another payload has to wait %v", wait)
	}
	exec(t, pool, "UPDATE jobs SET created_at = now() - interval '61 seconds'")
	if wait := add("1"); wait != 0 {
		t.Errorf("after a minute: wait %v", wait)
	}
}
