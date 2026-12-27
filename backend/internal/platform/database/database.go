// Package database opens the PostgreSQL connection pool shared by all modules and runs
// work of several modules in one transaction (tx.go, ADR-0003). The schema is created by
// the migrations in backend/migrations.
package database

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/config"
)

// connectTimeout limits the first connection attempt at start-up.
const connectTimeout = 5 * time.Second

// Open creates the connection pool and checks that the database answers.
func Open(ctx context.Context, cfg config.Postgres) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, ConnString(cfg))
	if err != nil {
		return nil, fmt.Errorf("database: create pool: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("database: connect to %s:%d: %w", cfg.Host, cfg.Port, err)
	}
	return pool, nil
}

// ConnString builds a PostgreSQL URL from the configuration. The user name and the password
// are escaped, so they may contain any characters.
func ConnString(cfg config.Postgres) string {
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(cfg.User, cfg.Password),
		Host:     net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)),
		Path:     "/" + cfg.DB,
		RawQuery: "sslmode=disable",
	}
	return u.String()
}
