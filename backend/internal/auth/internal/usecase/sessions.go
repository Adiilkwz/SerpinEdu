package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/auth/internal/domain"
)

type (
	Accounts interface {
		// ByEmail returns the account and its password hash; found is false for an unknown email.
		ByEmail(ctx context.Context, email string) (a domain.Account, passwordHash string, found bool, err error)
		ByID(ctx context.Context, id string) (a domain.Account, found bool, err error)
	}
	Passwords interface {
		Verify(password, hash string) (bool, error)
	}
	AccessTokens interface {
		Issue(a domain.Account) (string, error)
	}
	RefreshTokens interface {
		New() (token, hash string)
		Hash(token string) string
	}
	RefreshTokenStore interface {
		Add(ctx context.Context, userID, hash string, expiresAt time.Time) error
		// Revoke revokes a valid token and returns its user. ok is false if the token is
		// unknown, expired or already revoked, so of two parallel calls only one gets ok.
		Revoke(ctx context.Context, hash string, now time.Time) (userID string, ok bool, err error)
	}
	Transactor interface {
		WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
	}
)

type Deps struct {
	Accounts      Accounts
	Passwords     Passwords
	AccessTokens  AccessTokens
	RefreshTokens RefreshTokens
	Store         RefreshTokenStore
	Tx            Transactor
	Now           func() time.Time
	AccessTTL     time.Duration
	RefreshTTL    time.Duration
	// DummyHash is checked when the email is unknown, so the response takes the same time
	// as for a wrong password and does not reveal which emails are registered.
	DummyHash string
}

type Sessions struct {
	d Deps
}

func New(d Deps) *Sessions {
	return &Sessions{d: d}
}

func (s *Sessions) LogIn(ctx context.Context, email, password string) (domain.Session, error) {
	account, hash, found, err := s.d.Accounts.ByEmail(ctx, email)
	if err != nil {
		return domain.Session{}, err
	}
	if !found {
		hash = s.d.DummyHash
	}
	match, err := s.d.Passwords.Verify(password, hash)
	if err != nil {
		return domain.Session{}, err
	}
	if !found || !match {
		return domain.Session{}, domain.ErrInvalidCredentials
	}
	return s.open(ctx, account)
}

// Refresh replaces the refresh token with a new one (ADR-0009). The role is read again, so
// a changed role gets into the new access token.
func (s *Sessions) Refresh(ctx context.Context, refreshToken string) (domain.Session, error) {
	var session domain.Session
	err := s.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		userID, ok, err := s.d.Store.Revoke(ctx, s.d.RefreshTokens.Hash(refreshToken), s.d.Now())
		if err != nil {
			return err
		}
		if !ok {
			return domain.ErrInvalidRefreshToken
		}
		account, found, err := s.d.Accounts.ByID(ctx, userID)
		if err != nil {
			return err
		}
		if !found {
			return domain.ErrInvalidRefreshToken
		}
		session, err = s.open(ctx, account)
		return err
	})
	if err != nil {
		return domain.Session{}, err
	}
	return session, nil
}

func (s *Sessions) LogOut(ctx context.Context, refreshToken string) error {
	_, ok, err := s.d.Store.Revoke(ctx, s.d.RefreshTokens.Hash(refreshToken), s.d.Now())
	if err != nil {
		return err
	}
	if !ok {
		return domain.ErrInvalidRefreshToken
	}
	return nil
}

func (s *Sessions) open(ctx context.Context, account domain.Account) (domain.Session, error) {
	access, err := s.d.AccessTokens.Issue(account)
	if err != nil {
		return domain.Session{}, err
	}
	refresh, hash := s.d.RefreshTokens.New()
	if err := s.d.Store.Add(ctx, account.UserID, hash, s.d.Now().Add(s.d.RefreshTTL)); err != nil {
		return domain.Session{}, fmt.Errorf("auth: open a session: %w", err)
	}
	return domain.Session{
		Account:          account,
		AccessToken:      access,
		AccessExpiresIn:  s.d.AccessTTL,
		RefreshToken:     refresh,
		RefreshExpiresIn: s.d.RefreshTTL,
	}, nil
}
