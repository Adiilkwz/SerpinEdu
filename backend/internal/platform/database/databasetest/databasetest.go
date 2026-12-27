// Package databasetest gives a test its own PostgreSQL database with all migrations applied
// (verification plan, section 3.1). Repository tests, API tests with httptest and tests of
// transactions use it.
//
// The tests need the variable TEST_DATABASE_URL: the address of a PostgreSQL server and a
// user that may create databases (see README, "Backend tests"). Without it the tests are
// skipped, so `make test` also works on a computer without PostgreSQL. In CI a missing
// variable fails the test, so these tests are never skipped there.
package databasetest

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// EnvURL is the variable with the address of the PostgreSQL server for tests.
const EnvURL = "TEST_DATABASE_URL"

// setupTimeout limits creating the database and applying the migrations.
const setupTimeout = time.Minute

// New creates an empty database for the test, applies the migrations from
// backend/migrations and returns a connection pool to it. The database is dropped when the
// test ends.
func New(t testing.TB) *pgxpool.Pool {
	t.Helper()

	serverURL := os.Getenv(EnvURL)
	if serverURL == "" {
		if os.Getenv("CI") == "true" {
			t.Fatalf("%s is not set; tests with PostgreSQL must run in CI", EnvURL)
		}
		t.Skipf("%s is not set; skipping a test with PostgreSQL (see README, \"Backend tests\")", EnvURL)
	}

	migrations, err := migrationFiles()
	if err != nil {
		t.Fatalf("databasetest: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), setupTimeout)
	defer cancel()

	name, err := randomName()
	if err != nil {
		t.Fatalf("databasetest: %v", err)
	}
	if err := execOnServer(ctx, serverURL, "CREATE DATABASE "+pgx.Identifier{name}.Sanitize()); err != nil {
		t.Fatalf("databasetest: create database: %v", err)
	}
	t.Cleanup(func() {
		dropCtx, dropCancel := context.WithTimeout(context.Background(), setupTimeout)
		defer dropCancel()
		sql := "DROP DATABASE IF EXISTS " + pgx.Identifier{name}.Sanitize() + " WITH (FORCE)"
		if err := execOnServer(dropCtx, serverURL, sql); err != nil {
			t.Errorf("databasetest: drop database %s: %v", name, err)
		}
	})

	cfg, err := pgxpool.ParseConfig(serverURL)
	if err != nil {
		t.Fatalf("databasetest: parse %s: %v", EnvURL, err)
	}
	cfg.ConnConfig.Database = name
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatalf("databasetest: connect to %s: %v", name, err)
	}
	// Registered after the drop, so it runs first: the pool is closed before the database
	// is dropped.
	t.Cleanup(pool.Close)

	for _, file := range migrations {
		sql, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("databasetest: %v", err)
		}
		// Without arguments, pgx sends the file as one simple query, so a file with several
		// statements runs in one implicit transaction, as with golang-migrate.
		if _, err := pool.Exec(ctx, string(sql)); err != nil {
			t.Fatalf("databasetest: apply %s: %v", filepath.Base(file), err)
		}
	}
	return pool
}

// execOnServer runs one statement in the maintenance database given by TEST_DATABASE_URL.
func execOnServer(ctx context.Context, serverURL, sql string) error {
	conn, err := pgx.Connect(ctx, serverURL)
	if err != nil {
		return fmt.Errorf("connect to %s: %w", EnvURL, err)
	}
	defer conn.Close(context.WithoutCancel(ctx))
	_, err = conn.Exec(ctx, sql)
	return err
}

// randomName returns a new database name, so parallel test packages do not collide.
func randomName() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("random database name: %w", err)
	}
	return "test_" + hex.EncodeToString(b), nil
}

// migrationFiles returns the .up.sql files of backend/migrations in the order of their
// numbers. The folder is found from the working directory of the test, which is inside the
// backend module.
func migrationFiles() ([]string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			break
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return nil, errors.New("go.mod of the backend module not found")
		}
		dir = parent
	}

	files, err := filepath.Glob(filepath.Join(dir, "migrations", "*.up.sql"))
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no migrations in %s", filepath.Join(dir, "migrations"))
	}
	// The numbers have leading zeros, so the order of the names is the order of the numbers.
	sort.Strings(files)
	return files, nil
}
