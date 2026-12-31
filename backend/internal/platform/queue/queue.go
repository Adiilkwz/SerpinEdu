// Package queue keeps background jobs in the table jobs and runs them (ADR-0006).
package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/database"
)

// Enqueue adds a job. Inside a transaction the job exists only if the transaction commits.
// The payload is stored as plain JSON, so it must not contain secrets.
func Enqueue(ctx context.Context, db database.DB, jobType string, payload any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("queue: payload of %s: %w", jobType, err)
	}
	_, err = database.Conn(ctx, db).Exec(ctx, `INSERT INTO jobs (type, payload) VALUES ($1, $2)`, jobType, data)
	if err != nil {
		return fmt.Errorf("queue: add %s: %w", jobType, err)
	}
	return nil
}

// EnqueueAtMostEvery adds a job unless the same job (type and payload) was added less than
// interval ago; then it returns the time left to wait. It must run in a transaction, which
// holds the lock that makes parallel calls wait for each other.
func EnqueueAtMostEvery(ctx context.Context, db database.DB, interval time.Duration, jobType string, payload any) (wait time.Duration, err error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return 0, fmt.Errorf("queue: payload of %s: %w", jobType, err)
	}
	conn := database.Conn(ctx, db)
	if _, err := conn.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1 || $2))`, jobType, string(data)); err != nil {
		return 0, fmt.Errorf("queue: lock %s: %w", jobType, err)
	}
	var left *float64
	err = conn.QueryRow(ctx, `
		SELECT $3::float8 - extract(epoch FROM clock_timestamp() - max(created_at))::float8
		FROM jobs
		WHERE type = $1 AND payload = $2::jsonb`, jobType, data, interval.Seconds()).Scan(&left)
	if err != nil {
		return 0, fmt.Errorf("queue: last %s: %w", jobType, err)
	}
	if left != nil && *left > 0 {
		return time.Duration(*left * float64(time.Second)), nil
	}
	return 0, Enqueue(ctx, db, jobType, payload)
}
