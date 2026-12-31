package usecase

import (
	"context"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/user/internal/domain"
)

type Repository interface {
	ByID(ctx context.Context, id string) (domain.User, error)
	NamesByID(ctx context.Context, ids []string) (map[string]string, error)
	CredentialsByEmail(ctx context.Context, email string) (domain.Credentials, error)
	CreateStudent(ctx context.Context, u domain.NewUser) (id string, err error)
	ConfirmEmail(ctx context.Context, id string) error
}

// Users looks up accounts
type Users struct {
	repo Repository
}

func New(repo Repository) *Users {
	return &Users{repo: repo}
}

func (u *Users) ByID(ctx context.Context, id string) (domain.User, error) {
	return u.repo.ByID(ctx, id)
}

func (u *Users) NamesByID(ctx context.Context, ids []string) (map[string]string, error) {
	if len(ids) == 0 {
		return map[string]string{}, nil
	}
	return u.repo.NamesByID(ctx, ids)
}

func (u *Users) CredentialsByEmail(ctx context.Context, email string) (domain.Credentials, error) {
	return u.repo.CredentialsByEmail(ctx, email)
}

func (u *Users) CreateStudent(ctx context.Context, n domain.NewUser) (string, error) {
	return u.repo.CreateStudent(ctx, n)
}

func (u *Users) ConfirmEmail(ctx context.Context, id string) error {
	return u.repo.ConfirmEmail(ctx, id)
}
