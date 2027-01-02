package user

import (
	"context"
	"errors"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/auth/internal/domain"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/auth/internal/usecase"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/user"
)

type Module interface {
	ByID(ctx context.Context, id string) (user.User, error)
	CredentialsByEmail(ctx context.Context, email string) (user.Credentials, error)
	CreateStudent(ctx context.Context, u user.NewUser) (string, error)
	ConfirmEmail(ctx context.Context, id string) error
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

func (a *Accounts) Create(ctx context.Context, r domain.Registration, passwordHash string) (string, error) {
	id, err := a.users.CreateStudent(ctx, user.NewUser{
		Name:              r.Name,
		Email:             r.Email,
		PasswordHash:      passwordHash,
		InterfaceLanguage: r.InterfaceLanguage,
		TimeZone:          r.TimeZone,
	})
	if errors.Is(err, user.ErrEmailTaken) {
		return "", domain.ErrEmailTaken
	}
	return id, err
}

func (a *Accounts) Contact(ctx context.Context, userID string) (usecase.Contact, bool, error) {
	u, err := a.users.ByID(ctx, userID)
	if errors.Is(err, user.ErrNotFound) {
		return usecase.Contact{}, false, nil
	}
	if err != nil {
		return usecase.Contact{}, false, err
	}
	return usecase.Contact{Name: u.Name, Email: u.Email, Language: u.InterfaceLanguage, EmailConfirmed: u.EmailConfirmed}, true, nil
}

func (a *Accounts) ConfirmEmail(ctx context.Context, userID string) error {
	return a.users.ConfirmEmail(ctx, userID)
}
