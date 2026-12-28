package user

import (
	"context"
	"errors"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/auth/internal/domain"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/user"
)

type Module interface {
	ByID(ctx context.Context, id string) (user.User, error)
	CredentialsByEmail(ctx context.Context, email string) (user.Credentials, error)
}

type Accounts struct {
	users Module
}

func NewAccounts(users Module) *Accounts {
	return &Accounts{users: users}
}

func (a *Accounts) ByEmail(ctx context.Context, email string) (domain.Account, string, bool, error) {
	c, err := a.users.CredentialsByEmail(ctx, email)
	if errors.Is(err, user.ErrNotFound) {
		return domain.Account{}, "", false, nil
	}
	if err != nil {
		return domain.Account{}, "", false, err
	}
	return domain.Account{UserID: c.UserID, Role: c.Role}, c.PasswordHash, true, nil
}

func (a *Accounts) ByID(ctx context.Context, id string) (domain.Account, bool, error) {
	u, err := a.users.ByID(ctx, id)
	if errors.Is(err, user.ErrNotFound) {
		return domain.Account{}, false, nil
	}
	if err != nil {
		return domain.Account{}, false, err
	}
	return domain.Account{UserID: u.ID, Role: u.Role}, true, nil
}
