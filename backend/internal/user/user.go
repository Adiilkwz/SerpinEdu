package user

import (
	"context"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/database"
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

// Module is the user module.
type Module struct {
	users *usecase.Users
}

// New creates the user module.
func New(db database.DB) *Module {
	return &Module{users: usecase.New(postgres.New(db))}
}

func (m *Module) ByID(ctx context.Context, id string) (User, error) {
	return m.users.ByID(ctx, id)
}

func (m *Module) NamesByID(ctx context.Context, ids []string) (map[string]string, error) {
	return m.users.NamesByID(ctx, ids)
}
