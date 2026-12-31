package jobs

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/database"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/queue"
)

const TypeConfirmationEmail = "auth.confirmation_email"

type confirmationPayload struct {
	UserID string `json:"user_id"`
}

type Confirmations struct {
	db database.DB
}

func NewConfirmations(db database.DB) *Confirmations {
	return &Confirmations{db: db}
}

func (c *Confirmations) Request(ctx context.Context, userID string, interval time.Duration) (time.Duration, error) {
	return queue.EnqueueAtMostEvery(ctx, c.db, interval, TypeConfirmationEmail, confirmationPayload{UserID: userID})
}

// ConfirmationHandler reads the job and calls send with the ID of the user.
func ConfirmationHandler(send func(ctx context.Context, userID string) error) queue.Handler {
	return func(ctx context.Context, data json.RawMessage) error {
		var p confirmationPayload
		if err := json.Unmarshal(data, &p); err != nil {
			return fmt.Errorf("auth: payload of the job: %w", err)
		}
		return send(ctx, p.UserID)
	}
}
