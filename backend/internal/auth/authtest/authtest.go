package authtest

import (
	"testing"
	"time"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/auth/internal/adapter/token"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/config"
)

// Config returns settings of the tokens for tests.
func Config() config.JWT {
	return config.JWT{Secret: "a-test-secret-of-32-characters!!", AccessTTL: 15 * time.Minute, RefreshTTL: 30 * 24 * time.Hour}
}

func Bearer(t testing.TB, cfg config.JWT, userID, role string) string {
	t.Helper()
	signed, err := token.NewManager(cfg.Secret, cfg.AccessTTL, time.Now).
		Issue(token.Access{UserID: userID, Role: role})
	if err != nil {
		t.Fatalf("authtest: %v", err)
	}
	return "Bearer " + signed
}
