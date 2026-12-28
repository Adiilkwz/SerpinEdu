package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/database"
)

type RefreshTokens struct {
	db database.DB
}

func NewRefreshTokens(db database.DB) *RefreshTokens {
	return &RefreshTokens{db: db}
}

func (r *RefreshTokens) Add(ctx context.Context, userID, hash string, expiresAt time.Time) error {
	_, err := database.Conn(ctx, r.db).Exec(ctx,
		`INSERT INTO refresh_tokens (user_id, token_hash, expires_at) VALUES ($1, $2, $3)`,
		userID, hash, expiresAt)
	if err != nil {
		return fmt.Errorf("auth: add a refresh token: %w", err)
	}
	return nil
}

// Revoke checks and revokes the token in one statement, so two parallel requests with the
// same token cannot both succeed.
func (r *RefreshTokens) Revoke(ctx context.Context, hash string, now time.Time) (string, bool, error) {
	var userID string
	err := database.Conn(ctx, r.db).QueryRow(ctx, `
		UPDATE refresh_tokens
		SET revoked_at = $2
		WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > $2
		RETURNING user_id`, hash, now).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("auth: revoke a refresh token: %w", err)
	}
	return userID, true, nil
}
