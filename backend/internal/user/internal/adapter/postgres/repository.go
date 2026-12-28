package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/database"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/user/internal/domain"
)

type Repository struct {
	db database.DB
}

func New(db database.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) ByID(ctx context.Context, id string) (domain.User, error) {
	u := domain.User{}
	err := database.Conn(ctx, r.db).QueryRow(ctx, `
		SELECT id, name, email, role, email_confirmed_at IS NOT NULL, interface_language, time_zone
		FROM users
		WHERE id = $1`, id).
		Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.EmailConfirmed, &u.InterfaceLanguage, &u.TimeZone)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.User{}, fmt.Errorf("user: read a user: %w", err)
	}
	return u, nil
}

func (r *Repository) NamesByID(ctx context.Context, ids []string) (map[string]string, error) {
	rows, err := database.Conn(ctx, r.db).Query(ctx,
		`SELECT id, name FROM users WHERE id = ANY($1::uuid[])`, ids)
	if err != nil {
		return nil, fmt.Errorf("user: read names: %w", err)
	}
	names := make(map[string]string, len(ids))
	var id, name string
	if _, err := pgx.ForEachRow(rows, []any{&id, &name}, func() error {
		names[id] = name
		return nil
	}); err != nil {
		return nil, fmt.Errorf("user: read names: %w", err)
	}
	return names, nil
}
