package user

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/database"
	userhttp "github.com/Adiilkwz/SerpinEdu/backend/internal/user/internal/adapter/http"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/user/internal/adapter/postgres"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/user/internal/domain"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/user/internal/usecase"
)

const (
	RoleStudent       = domain.RoleStudent
	RoleAuthor        = domain.RoleAuthor
	RoleAdministrator = domain.RoleAdministrator
)

var ErrNotFound = domain.ErrNotFound

type User = domain.User

type Credentials = domain.Credentials

// Module is the user module.
type Module struct {
	users   *usecase.Users
	handler *userhttp.Handler
}

// New creates the user module.
func New(db database.DB, logger *slog.Logger) *Module {
	users := usecase.New(postgres.New(db))
	return &Module{users: users, handler: userhttp.NewHandler(users, logger)}
}

func (m *Module) ByID(ctx context.Context, id string) (User, error) {
	return m.users.ByID(ctx, id)
}

func (m *Module) NamesByID(ctx context.Context, ids []string) (map[string]string, error) {
	return m.users.NamesByID(ctx, ids)
}

// CredentialsByEmail is only for the auth module. The letter case of the email is ignored.
func (m *Module) CredentialsByEmail(ctx context.Context, email string) (Credentials, error) {
	return m.users.CredentialsByEmail(ctx, email)
}

func (m *Module) CurrentUserHandler() http.HandlerFunc {
	return m.handler.GetCurrentUser
}
