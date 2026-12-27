package database_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/database"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/database/databasetest"
)

// newTestDB returns a test database with an empty table for the tests of transactions.
func newTestDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool := databasetest.New(t)
	if _, err := pool.Exec(context.Background(), "CREATE TABLE tx_test (n int NOT NULL)"); err != nil {
		t.Fatalf("create table: %v", err)
	}
	return pool
}

// insert adds a row through the transaction of ctx, if there is one.
func insert(ctx context.Context, pool *pgxpool.Pool, n int) error {
	_, err := database.Conn(ctx, pool).Exec(ctx, "INSERT INTO tx_test (n) VALUES ($1)", n)
	return err
}

// count returns the number of committed rows.
func count(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), "SELECT count(*) FROM tx_test").Scan(&n); err != nil {
		t.Fatalf("count rows: %v", err)
	}
	return n
}

func TestWithinTxCommitsWhenFnSucceeds(t *testing.T) {
	pool := newTestDB(t)
	tr := database.NewTransactor(pool)

	err := tr.WithinTx(context.Background(), func(ctx context.Context) error {
		if err := insert(ctx, pool, 1); err != nil {
			return err
		}
		return insert(ctx, pool, 2)
	})
	if err != nil {
		t.Fatalf("WithinTx: %v", err)
	}
	if got := count(t, pool); got != 2 {
		t.Errorf("%d rows committed, want 2", got)
	}
}

func TestWithinTxRollsBackWhenFnFails(t *testing.T) {
	pool := newTestDB(t)
	tr := database.NewTransactor(pool)
	errFailed := errors.New("second step failed")

	err := tr.WithinTx(context.Background(), func(ctx context.Context) error {
		if err := insert(ctx, pool, 1); err != nil {
			return err
		}
		return errFailed
	})
	if !errors.Is(err, errFailed) {
		t.Fatalf("WithinTx returned %v, want the error of fn", err)
	}
	if got := count(t, pool); got != 0 {
		t.Errorf("%d rows committed after an error, want 0", got)
	}
}

func TestWithinTxRollsBackAndRaisesPanicAgain(t *testing.T) {
	pool := newTestDB(t)
	tr := database.NewTransactor(pool)

	func() {
		defer func() {
			if p := recover(); p != "boom" {
				t.Errorf("recovered %v, want the panic of fn", p)
			}
		}()
		_ = tr.WithinTx(context.Background(), func(ctx context.Context) error {
			if err := insert(ctx, pool, 1); err != nil {
				return err
			}
			panic("boom")
		})
	}()

	if got := count(t, pool); got != 0 {
		t.Errorf("%d rows committed after a panic, want 0", got)
	}
}

func TestWithinTxNestedCallJoinsOuterTransaction(t *testing.T) {
	pool := newTestDB(t)
	tr := database.NewTransactor(pool)
	errOuter := errors.New("outer step failed")

	err := tr.WithinTx(context.Background(), func(ctx context.Context) error {
		if err := insert(ctx, pool, 1); err != nil {
			return err
		}
		// For example, learning calls a use case of gamification that also uses WithinTx.
		if err := tr.WithinTx(ctx, func(ctx context.Context) error { return insert(ctx, pool, 2) }); err != nil {
			return err
		}
		// The nested call has not committed anything yet.
		if got := count(t, pool); got != 0 {
			t.Errorf("%d rows visible outside the transaction before the end, want 0", got)
		}
		return errOuter
	})
	if !errors.Is(err, errOuter) {
		t.Fatalf("WithinTx returned %v, want the error of the outer fn", err)
	}
	if got := count(t, pool); got != 0 {
		t.Errorf("%d rows committed, want 0: the nested call must be rolled back with the outer one", got)
	}
}

func TestConnSeesUncommittedRowsOnlyInsideTransaction(t *testing.T) {
	pool := newTestDB(t)
	tr := database.NewTransactor(pool)

	err := tr.WithinTx(context.Background(), func(ctx context.Context) error {
		if err := insert(ctx, pool, 1); err != nil {
			return err
		}
		var inside int
		if err := database.Conn(ctx, pool).QueryRow(ctx, "SELECT count(*) FROM tx_test").Scan(&inside); err != nil {
			return err
		}
		if inside != 1 {
			t.Errorf("%d rows visible inside the transaction, want 1", inside)
		}
		// Without the transaction in the context, Conn uses the pool.
		var outside int
		if err := database.Conn(context.Background(), pool).QueryRow(ctx, "SELECT count(*) FROM tx_test").Scan(&outside); err != nil {
			return err
		}
		if outside != 0 {
			t.Errorf("%d rows visible outside the transaction, want 0", outside)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("WithinTx: %v", err)
	}
}
