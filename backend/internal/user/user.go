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

var (
	ErrNotFound   = domain.ErrNotFound
	ErrEmailTaken = domain.ErrEmailTaken
)

type User = domain.User

type Credentials = domain.Credentials

type NewUser = domain.NewUser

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

// CreateStudent adds an account with the role student and returns its ID, or ErrEmailTaken.
func (m *Module) CreateStudent(ctx context.Context, u NewUser) (string, error) {
	return m.users.CreateStudent(ctx, u)
}

func (m *Module) ConfirmEmail(ctx context.Context, id string) error {
	return m.users.ConfirmEmail(ctx, id)
}

func (m *Module) CurrentUserHandler() http.HandlerFunc {
	return m.handler.GetCurrentUser
}
