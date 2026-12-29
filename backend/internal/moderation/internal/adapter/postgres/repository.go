// Package postgres implements the repository of the moderation module with PostgreSQL
// (table moderation_decisions, migration 000009).
package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/database"
)

// Repository stores the decisions. Every method runs in the transaction of the context,
// if there is one (database.Conn, ADR-0008 rule 4).
type Repository struct {
	db database.DB
}

// New creates the repository.
func New(db database.DB) *Repository {
	return &Repository{db: db}
}

// InsertDecision stores a decision and returns its time.
func (r *Repository) InsertDecision(ctx context.Context, courseID, administratorID, decision string,
	comment *string) (time.Time, error) {
	var decidedAt time.Time
	err := database.Conn(ctx, r.db).QueryRow(ctx, `
		INSERT INTO moderation_decisions (course_id, administrator_id, decision, comment)
		VALUES ($1, $2, $3, $4)
		RETURNING decided_at`, courseID, administratorID, decision, comment).Scan(&decidedAt)
	if err != nil {
		return time.Time{}, fmt.Errorf("insert moderation decision: %w", err)
	}
	return decidedAt, nil
}

// LatestComment returns the comment of the latest decision on a course, or "" if there is
// no decision or the latest one has no comment.
func (r *Repository) LatestComment(ctx context.Context, courseID string) (string, error) {
	var comment *string
	err := database.Conn(ctx, r.db).QueryRow(ctx, `
		SELECT comment FROM moderation_decisions
		WHERE course_id = $1
		ORDER BY decided_at DESC, id DESC
		LIMIT 1`, courseID).Scan(&comment)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read moderation comment: %w", err)
	}
	if comment == nil {
		return "", nil
	}
	return *comment, nil
}
