package databasetest

import (
	"context"
	"os"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestNewAppliesMigrations(t *testing.T) {
	pool := New(t)
	ctx := context.Background()

	// The seed migration adds the roles.
	rows, err := pool.Query(ctx, "SELECT code FROM roles ORDER BY code")
	if err != nil {
		t.Fatalf("query roles: %v", err)
	}
	roles, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatalf("read roles: %v", err)
	}
	if want := []string{"administrator", "author", "student"}; !slices.Equal(roles, want) {
		t.Errorf("roles %v, want %v", roles, want)
	}
}

func TestNewGivesEveryTestItsOwnDatabase(t *testing.T) {
	first, second := New(t), New(t)
	ctx := context.Background()

	if _, err := first.Exec(ctx, "INSERT INTO roles (code) VALUES ('only_in_first')"); err != nil {
		t.Fatalf("insert: %v", err)
	}
	var n int
	if err := second.QueryRow(ctx, "SELECT count(*) FROM roles WHERE code = 'only_in_first'").Scan(&n); err != nil {
		t.Fatalf("count: %v", err)
	}
	if n != 0 {
		t.Errorf("the second database sees a row of the first one")
	}
}

func TestNewDropsDatabaseWhenTestEnds(t *testing.T) {
	var name string
	t.Run("uses a database", func(t *testing.T) {
		pool := New(t)
		if err := pool.QueryRow(context.Background(), "SELECT current_database()").Scan(&name); err != nil {
			t.Fatalf("current database: %v", err)
		}
	})
	if name == "" {
		t.Skip("the subtest did not get a database")
	}

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, os.Getenv(EnvURL))
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer conn.Close(ctx)

	var exists bool
	if err := conn.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)", name).Scan(&exists); err != nil {
		t.Fatalf("check database: %v", err)
	}
	if exists {
		t.Errorf("database %s still exists after the test", name)
	}
}
