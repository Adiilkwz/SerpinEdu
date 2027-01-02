package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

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

func (r *Repository) CredentialsByEmail(ctx context.Context, email string) (domain.Credentials, error) {
	c := domain.Credentials{}
	err := database.Conn(ctx, r.db).QueryRow(ctx,
		`SELECT id, role, password_hash FROM users WHERE lower(email) = lower($1)`, email).
		Scan(&c.UserID, &c.Role, &c.PasswordHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Credentials{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Credentials{}, fmt.Errorf("user: read credentials: %w", err)
	}
	return c, nil
}

func (r *Repository) CreateStudent(ctx context.Context, u domain.NewUser) (string, error) {
	var id string
	err := database.Conn(ctx, r.db).QueryRow(ctx, `
		INSERT INTO users (name, email, password_hash, role, interface_language, time_zone)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id`,
		u.Name, u.Email, u.PasswordHash, domain.RoleStudent, u.InterfaceLanguage, u.TimeZone).Scan(&id)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.ConstraintName == "users_email_key" {
		return "", domain.ErrEmailTaken
	}
	if err != nil {
		return "", fmt.Errorf("user: create: %w", err)
	}
	return id, nil
}

func (r *Repository) ConfirmEmail(ctx context.Context, id string) error {
	_, err := database.Conn(ctx, r.db).Exec(ctx, `
		UPDATE users SET email_confirmed_at = now(), updated_at = now()
		WHERE id = $1 AND email_confirmed_at IS NULL`, id)
	if err != nil {
		return fmt.Errorf("user: confirm the email: %w", err)
	}
	return nil
}
