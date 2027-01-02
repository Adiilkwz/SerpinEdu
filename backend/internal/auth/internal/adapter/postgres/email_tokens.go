package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/database"
)

const purposeConfirmation = "email_confirmation"

type EmailTokens struct {
	db database.DB
}

func NewEmailTokens(db database.DB) *EmailTokens {
	return &EmailTokens{db: db}
}

// Replace runs in a transaction, so there is always at most one valid token.
func (r *EmailTokens) Replace(ctx context.Context, userID, hash string, expiresAt time.Time) error {
	conn := database.Conn(ctx, r.db)
	if _, err := conn.Exec(ctx, `
		UPDATE email_tokens SET used_at = now()
		WHERE user_id = $1 AND purpose = $2 AND used_at IS NULL`, userID, purposeConfirmation); err != nil {
		return fmt.Errorf("auth: cancel email tokens: %w", err)
	}
	if _, err := conn.Exec(ctx, `
		INSERT INTO email_tokens (user_id, purpose, token_hash, expires_at)
		VALUES ($1, $2, $3, $4)`, userID, purposeConfirmation, hash, expiresAt); err != nil {
		return fmt.Errorf("auth: add an email token: %w", err)
	}
	return nil
}

func (r *EmailTokens) Use(ctx context.Context, hash string, now time.Time) (string, bool, error) {
	var userID string
	err := database.Conn(ctx, r.db).QueryRow(ctx, `
		UPDATE email_tokens
		SET used_at = $3
		WHERE token_hash = $1 AND purpose = $2 AND used_at IS NULL AND expires_at > $3
		RETURNING user_id`, hash, purposeConfirmation, now).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("auth: use an email token: %w", err)
	}
	return userID, true, nil
}
