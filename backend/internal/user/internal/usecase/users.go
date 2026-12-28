package usecase

import (
	"context"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/user/internal/domain"
)

type Repository interface {
	ByID(ctx context.Context, id string) (domain.User, error)
	NamesByID(ctx context.Context, ids []string) (map[string]string, error)
	CredentialsByEmail(ctx context.Context, email string) (domain.Credentials, error)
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
