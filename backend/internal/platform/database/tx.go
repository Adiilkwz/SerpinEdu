package database

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// DB runs SQL statements. Both the connection pool and a transaction implement it, so a
// repository works the same way inside and outside a transaction.
type DB interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// txKey is the key of the current transaction in a context.
type txKey struct{}

// Transactor runs work of several modules in one transaction (ADR-0003, ADR-0008 rule 4).
// Use cases declare a port with the method WithinTx in their own usecase package, and the
// composition root passes a Transactor to them.
type Transactor struct {
	pool *pgxpool.Pool
}

// NewTransactor creates a Transactor that starts transactions on the pool.
func NewTransactor(pool *pgxpool.Pool) *Transactor {
	return &Transactor{pool: pool}
}

// WithinTx runs fn in a transaction. The transaction is passed to fn in the context, and
// repositories get it with Conn. The transaction is committed when fn returns nil and rolled
// back when fn returns an error or panics; the panic is raised again after the rollback.
//
// If ctx already holds a transaction, fn runs in it, and the outermost WithinTx commits or
// rolls back. An error of a nested call must therefore be returned to the outer call.
func (t *Transactor) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return fn(ctx)
	}

	tx, err := t.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("database: begin transaction: %w", err)
	}

	// The rollback does not depend on the request context, so a cancelled request still
	// ends its transaction.
	rollbackCtx := context.WithoutCancel(ctx)

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(rollbackCtx)
			panic(p)
		}
	}()

	if err := fn(context.WithValue(ctx, txKey{}, tx)); err != nil {
		if rbErr := tx.Rollback(rollbackCtx); rbErr != nil {
			return errors.Join(err, fmt.Errorf("database: roll back transaction: %w", rbErr))
		}
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("database: commit transaction: %w", err)
	}
	return nil
}

// Conn returns the transaction held by ctx, or db when ctx holds no transaction.
// Repositories call it at the start of every method:
//
//	row := database.Conn(ctx, r.pool).QueryRow(ctx, "SELECT ...", id)
func Conn(ctx context.Context, db DB) DB {
	if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return tx
	}
	return db
}
