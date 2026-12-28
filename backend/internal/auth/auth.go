package auth

import (
	"time"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/auth/internal/adapter/token"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/config"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/httpserver"
)

type Module struct {
	tokens *token.Manager
}

// New creates the authentication module.
func New(cfg config.JWT) *Module {
	return &Module{tokens: token.NewManager(cfg.Secret, cfg.AccessTTL, time.Now)}
}

func (m *Module) Authenticate(accessToken string) (httpserver.Principal, error) {
	a, err := m.tokens.Check(accessToken)
	if err != nil {
		return httpserver.Principal{}, err
	}
	return httpserver.Principal{UserID: a.UserID, Role: a.Role}, nil
}
