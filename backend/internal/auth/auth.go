package auth

import (
	"log/slog"
	"net/http"
	"time"

	authhttp "github.com/Adiilkwz/SerpinEdu/backend/internal/auth/internal/adapter/http"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/auth/internal/adapter/password"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/auth/internal/adapter/postgres"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/auth/internal/adapter/refreshtoken"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/auth/internal/adapter/token"
	authuser "github.com/Adiilkwz/SerpinEdu/backend/internal/auth/internal/adapter/user"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/auth/internal/usecase"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/config"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/database"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/httpserver"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/user"
)

type Module struct {
	tokens  *token.Manager
	handler *authhttp.Handler
}

type Deps struct {
	JWT   config.JWT
	DB    database.DB
	Tx    *database.Transactor
	Users *user.Module
	// SecureCookie is true where the system is deployed with HTTPS.
	SecureCookie bool
	Logger       *slog.Logger
}

// New creates the authentication module.
func New(d Deps) *Module {
	tokens := token.NewManager(d.JWT.Secret, d.JWT.AccessTTL, time.Now)
	sessions := usecase.New(usecase.Deps{
		Accounts:      authuser.NewAccounts(d.Users),
		Passwords:     password.Argon2id{},
		AccessTokens:  tokens,
		RefreshTokens: refreshtoken.Generator{},
		Store:         postgres.NewRefreshTokens(d.DB),
		Tx:            d.Tx,
		Now:           time.Now,
		AccessTTL:     d.JWT.AccessTTL,
		RefreshTTL:    d.JWT.RefreshTTL,
		DummyHash:     HashPassword("no account has this password"),
	})
	return &Module{tokens: tokens, handler: authhttp.NewHandler(sessions, d.SecureCookie, d.Logger)}
}

func (m *Module) Authenticate(accessToken string) (httpserver.Principal, error) {
	a, err := m.tokens.Check(accessToken)
	if err != nil {
		return httpserver.Principal{}, err
	}
	return httpserver.Principal{UserID: a.UserID, Role: a.Role}, nil
}

func (m *Module) LogInHandler() http.HandlerFunc   { return m.handler.LogIn }
func (m *Module) RefreshHandler() http.HandlerFunc { return m.handler.Refresh }
func (m *Module) LogOutHandler() http.HandlerFunc  { return m.handler.LogOut }

// HashPassword returns the hash stored in users.password_hash. Seed data uses it too.
func HashPassword(plain string) string {
	return password.Argon2id{}.Hash(plain)
}
