package user_test

import (
	"context"
	"errors"
	"log/slog"
	"maps"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/database"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/database/databasetest"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/user"
)

const unknownID = "00000000-0000-0000-0000-000000000000"

// insertUser adds an account and returns its ID.
func insertUser(t *testing.T, db database.DB, name, email, role string, confirmed bool) string {
	t.Helper()
	var id string
	err := db.QueryRow(context.Background(), `
		INSERT INTO users (name, email, password_hash, role, email_confirmed_at, interface_language, time_zone)
		VALUES ($1, $2, 'not-a-real-hash', $3, CASE WHEN $4 THEN now() END, 'ru', 'Asia/Almaty')
		RETURNING id`, name, email, role, confirmed).Scan(&id)
	if err != nil {
		t.Fatalf("insert user: %v", err)
	}
	return id
}

func newModule(t *testing.T) (*user.Module, *pgxpool.Pool) {
	t.Helper()
	pool := databasetest.New(t)
	return user.New(pool, slog.New(slog.DiscardHandler)), pool
}

func TestByIDReturnsAccount(t *testing.T) {
	m, pool := newModule(t)
	id := insertUser(t, pool, "Test Author", "author@example.com", user.RoleAuthor, true)

	got, err := m.ByID(context.Background(), id)
	if err != nil {
		t.Fatalf("ByID: %v", err)
	}
	want := user.User{
		ID: id, Name: "Test Author", Email: "author@example.com", Role: "author",
		EmailConfirmed: true, InterfaceLanguage: "ru", TimeZone: "Asia/Almaty",
	}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// Enrolment (DIP-38) refuses a user whose email is not confirmed.
func TestFRACC02_ByIDTellsWhetherEmailIsConfirmed(t *testing.T) {
	m, pool := newModule(t)
	ctx := context.Background()
	id := insertUser(t, pool, "Test Student", "student@example.com", user.RoleStudent, false)

	before, err := m.ByID(ctx, id)
	if err != nil {
		t.Fatalf("ByID: %v", err)
	}
	if before.EmailConfirmed {
		t.Error("the email is confirmed before the confirmation")
	}

	if _, err := pool.Exec(ctx, "UPDATE users SET email_confirmed_at = now() WHERE id = $1", id); err != nil {
		t.Fatalf("confirm: %v", err)
	}
	after, err := m.ByID(ctx, id)
	if err != nil {
		t.Fatalf("ByID: %v", err)
	}
	if !after.EmailConfirmed {
		t.Error("the email is not confirmed after the confirmation")
	}
}

func TestByIDUnknownUser(t *testing.T) {
	m, _ := newModule(t)

	if _, err := m.ByID(context.Background(), unknownID); !errors.Is(err, user.ErrNotFound) {
		t.Errorf("got %v, want ErrNotFound", err)
	}
}

func TestNamesByID(t *testing.T) {
	m, pool := newModule(t)
	ctx := context.Background()
	first := insertUser(t, pool, "First Author", "first@example.com", user.RoleAuthor, true)
	second := insertUser(t, pool, "Second Author", "second@example.com", user.RoleAuthor, true)
	insertUser(t, pool, "Not Requested", "third@example.com", user.RoleAuthor, true)

	got, err := m.NamesByID(ctx, []string{first, second, first, unknownID})
	if err != nil {
		t.Fatalf("NamesByID: %v", err)
	}
	if want := map[string]string{first: "First Author", second: "Second Author"}; !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}

	if got, err := m.NamesByID(ctx, nil); err != nil || len(got) != 0 {
		t.Errorf("without IDs: got %v, %v; want no names", got, err)
	}
}

func TestByIDSeesUserOfCurrentTransaction(t *testing.T) {
	m, pool := newModule(t)

	err := database.NewTransactor(pool).WithinTx(context.Background(), func(ctx context.Context) error {
		id := insertUser(t, database.Conn(ctx, pool), "New Student", "new@example.com", user.RoleStudent, false)
		_, err := m.ByID(ctx, id)
		return err
	})
	if err != nil {
		t.Errorf("ByID in the transaction: %v", err)
	}
}

func TestCredentialsByEmailIgnoresLetterCase(t *testing.T) {
	m, pool := newModule(t)
	ctx := context.Background()
	id := insertUser(t, pool, "Test Author", "Author@Example.com", user.RoleAuthor, true)

	got, err := m.CredentialsByEmail(ctx, "author@example.COM")
	if err != nil {
		t.Fatalf("CredentialsByEmail: %v", err)
	}
	if want := (user.Credentials{UserID: id, Role: "author", PasswordHash: "not-a-real-hash"}); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if _, err := m.CredentialsByEmail(ctx, "nobody@example.com"); !errors.Is(err, user.ErrNotFound) {
		t.Errorf("unknown email: %v, want ErrNotFound", err)
	}
}

func TestFRACC01_CreateStudent(t *testing.T) {
	m, _ := newModule(t)
	ctx := context.Background()
	n := user.NewUser{
		Name: "Test Student", Email: "Student@example.com", PasswordHash: "not-a-real-hash",
		InterfaceLanguage: "ru", TimeZone: "Asia/Almaty",
	}

	id, err := m.CreateStudent(ctx, n)
	if err != nil {
		t.Fatalf("CreateStudent: %v", err)
	}
	got, err := m.ByID(ctx, id)
	if err != nil {
		t.Fatalf("ByID: %v", err)
	}
	want := user.User{ID: id, Name: n.Name, Email: n.Email, Role: "student", InterfaceLanguage: "ru", TimeZone: "Asia/Almaty"}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}

	n.Email = "student@EXAMPLE.com"
	if _, err := m.CreateStudent(ctx, n); !errors.Is(err, user.ErrEmailTaken) {
		t.Errorf("the same email in other letters: %v, want ErrEmailTaken", err)
	}

	if err := m.ConfirmEmail(ctx, id); err != nil {
		t.Fatalf("ConfirmEmail: %v", err)
	}
	if got, err := m.ByID(ctx, id); err != nil || !got.EmailConfirmed {
		t.Errorf("after the confirmation: %+v, %v", got, err)
	}
}
