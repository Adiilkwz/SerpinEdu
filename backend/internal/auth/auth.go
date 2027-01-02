package auth

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/auth/internal/adapter/email"
	authhttp "github.com/Adiilkwz/SerpinEdu/backend/internal/auth/internal/adapter/http"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/auth/internal/adapter/jobs"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/auth/internal/adapter/password"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/auth/internal/adapter/postgres"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/auth/internal/adapter/randomtoken"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/auth/internal/adapter/token"
	authuser "github.com/Adiilkwz/SerpinEdu/backend/internal/auth/internal/adapter/user"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/auth/internal/usecase"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/config"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/database"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/httpserver"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/queue"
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
		RefreshTokens: randomtoken.Generator{},
		Store:         postgres.NewRefreshTokens(d.DB),
		Tx:            d.Tx,
		Now:           time.Now,
		AccessTTL:     d.JWT.AccessTTL,
		RefreshTTL:    d.JWT.RefreshTTL,
		DummyHash:     HashPassword("no account has this password"),
	})
	registrations := usecase.NewRegistrations(registrationDeps(d.DB, d.Tx, d.Users))
	return &Module{tokens: tokens, handler: authhttp.NewHandler(sessions, registrations, d.SecureCookie, d.Logger)}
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

func (m *Module) RegisterHandler() http.HandlerFunc           { return m.handler.Register }
func (m *Module) ConfirmEmailHandler() http.HandlerFunc       { return m.handler.ConfirmEmail }
func (m *Module) ResendConfirmationHandler() http.HandlerFunc { return m.handler.ResendConfirmation }

type JobDeps struct {
	DB    database.DB
	Tx    *database.Transactor
	Users *user.Module
	// Mailer sends the emails; BaseURL is the address of the web application in their links.
	Mailer  email.Sender
	BaseURL string
}

// HandleJobs registers the jobs of this module in the worker.
func HandleJobs(w *queue.Worker, d JobDeps) {
	deps := registrationDeps(d.DB, d.Tx, d.Users)
	deps.Mailer = email.NewConfirmations(d.Mailer, d.BaseURL)
	w.Handle(jobs.TypeConfirmationEmail, jobs.ConfirmationHandler(usecase.NewRegistrations(deps).SendConfirmation))
}

func registrationDeps(db database.DB, tx *database.Transactor, users *user.Module) usecase.RegistrationDeps {
	return usecase.RegistrationDeps{
		Accounts: authuser.NewAccounts(users),
		Password: password.Argon2id{},
		Jobs:     jobs.NewConfirmations(db),
		Tokens:   randomtoken.Generator{},
		Store:    postgres.NewEmailTokens(db),
		Tx:       tx,
		Now:      time.Now,
	}
}

// HashPassword returns the hash stored in users.password_hash. Seed data uses it too.
func HashPassword(plain string) string {
	return password.Argon2id{}.Hash(plain)
}
