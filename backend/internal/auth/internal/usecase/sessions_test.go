package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/auth/internal/domain"
)

var student = domain.Account{UserID: "student-id", Role: "student"}

type fakes struct {
	verified []string
	stored   map[string]time.Time
	accounts map[string]domain.Account
	issueErr error
}

func (f *fakes) ByEmail(_ context.Context, email string) (domain.Account, string, bool, error) {
	if email != "student@example.com" {
		return domain.Account{}, "", false, nil
	}
	return student, "student-hash", true, nil
}

func (f *fakes) ByID(_ context.Context, id string) (domain.Account, bool, error) {
	a, ok := f.accounts[id]
	return a, ok, nil
}

// Verify accepts the password "right" for every hash, also for the dummy one.
func (f *fakes) Verify(password, hash string) (bool, error) {
	f.verified = append(f.verified, hash)
	return password == "right", nil
}

func (f *fakes) Issue(a domain.Account) (string, error) { return "access:" + a.Role, f.issueErr }
func (f *fakes) New() (string, string)                  { return "new", "hash:new" }
func (f *fakes) Hash(token string) string               { return "hash:" + token }

func (f *fakes) Add(_ context.Context, _, hash string, expiresAt time.Time) error {
	f.stored[hash] = expiresAt
	return nil
}

func (f *fakes) Revoke(_ context.Context, hash string, now time.Time) (string, bool, error) {
	expiresAt, ok := f.stored[hash]
	if !ok || !expiresAt.After(now) {
		return "", false, nil
	}
	delete(f.stored, hash)
	return student.UserID, true, nil
}

func (f *fakes) WithinTx(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }

var now = time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)

func newSessions() (*Sessions, *fakes) {
	f := &fakes{
		stored:   map[string]time.Time{"hash:old": now.Add(time.Hour)},
		accounts: map[string]domain.Account{student.UserID: student},
	}
	return New(Deps{
		Accounts: f, Passwords: f, AccessTokens: f, RefreshTokens: f, Store: f, Tx: f,
		Now:       func() time.Time { return now },
		AccessTTL: 15 * time.Minute, RefreshTTL: 30 * 24 * time.Hour,
		DummyHash: "dummy-hash",
	}), f
}

func TestLogInOpensSession(t *testing.T) {
	s, f := newSessions()

	got, err := s.LogIn(context.Background(), "student@example.com", "right")
	if err != nil {
		t.Fatalf("LogIn: %v", err)
	}
	want := domain.Session{
		Account: student, AccessToken: "access:student", AccessExpiresIn: 15 * time.Minute,
		RefreshToken: "new", RefreshExpiresIn: 30 * 24 * time.Hour,
	}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if !f.stored["hash:new"].Equal(now.Add(30 * 24 * time.Hour)) {
		t.Errorf("stored tokens %v: want the hash of the new token for 30 days", f.stored)
	}
}

func TestFRACC03_LogInDoesNotRevealUnknownEmail(t *testing.T) {
	tests := []struct{ name, email, password, wantHash string }{
		{"wrong password", "student@example.com", "wrong", "student-hash"},
		{"unknown email", "nobody@example.com", "wrong", "dummy-hash"},
		{"unknown email with the password of the dummy hash", "nobody@example.com", "right", "dummy-hash"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, f := newSessions()
			if _, err := s.LogIn(context.Background(), tt.email, tt.password); !errors.Is(err, domain.ErrInvalidCredentials) {
				t.Errorf("got %v, want ErrInvalidCredentials", err)
			}
			if len(f.verified) != 1 || f.verified[0] != tt.wantHash {
				t.Errorf("checked hashes %v, want one check of %s", f.verified, tt.wantHash)
			}
		})
	}
}

func TestRefreshReadsRoleAgain(t *testing.T) {
	s, f := newSessions()
	f.accounts[student.UserID] = domain.Account{UserID: student.UserID, Role: "author"}

	got, err := s.Refresh(context.Background(), "old")
	if err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	if got.AccessToken != "access:author" {
		t.Errorf("access token %q does not have the new role", got.AccessToken)
	}
}

func TestRefreshRefusesInvalidToken(t *testing.T) {
	tests := map[string]func(f *fakes) (token string){
		"missing":                  func(*fakes) string { return "" },
		"unknown":                  func(*fakes) string { return "other" },
		"expired":                  func(f *fakes) string { f.stored["hash:old"] = now; return "old" },
		"account no longer exists": func(f *fakes) string { delete(f.accounts, student.UserID); return "old" },
	}
	for name, prepare := range tests {
		t.Run(name, func(t *testing.T) {
			s, f := newSessions()
			if _, err := s.Refresh(context.Background(), prepare(f)); !errors.Is(err, domain.ErrInvalidRefreshToken) {
				t.Errorf("got %v, want ErrInvalidRefreshToken", err)
			}
		})
	}
}

func TestLogOutRevokesTokenOnce(t *testing.T) {
	s, _ := newSessions()

	if err := s.LogOut(context.Background(), "old"); err != nil {
		t.Fatalf("LogOut: %v", err)
	}
	if err := s.LogOut(context.Background(), "old"); !errors.Is(err, domain.ErrInvalidRefreshToken) {
		t.Errorf("second logout: %v, want ErrInvalidRefreshToken", err)
	}
}
