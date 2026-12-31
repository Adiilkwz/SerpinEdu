package usecase

import (
	"context"
	"time"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/auth/internal/domain"
)

const (
	emailTokenTTL  = 24 * time.Hour
	resendInterval = time.Minute
)

type (
	NewAccounts interface {
		// Create returns domain.ErrEmailTaken if the email is already registered.
		Create(ctx context.Context, r domain.Registration, passwordHash string) (userID string, err error)
		Contact(ctx context.Context, userID string) (c Contact, found bool, err error)
		ConfirmEmail(ctx context.Context, userID string) error
	}
	PasswordHasher interface {
		Hash(password string) string
	}
	// ConfirmationJobs asks the worker to send the confirmation email. wait is not zero if
	// the previous email was requested less than interval ago.
	ConfirmationJobs interface {
		Request(ctx context.Context, userID string, interval time.Duration) (wait time.Duration, err error)
	}
	EmailTokenStore interface {
		// Replace makes the earlier confirmation tokens of the user invalid and adds a new one.
		Replace(ctx context.Context, userID, hash string, expiresAt time.Time) error
		// Use returns ok only for the first use of a valid token.
		Use(ctx context.Context, hash string, now time.Time) (userID string, ok bool, err error)
	}
	ConfirmationMailer interface {
		SendConfirmation(ctx context.Context, c Contact, token string) error
	}
)

type Contact struct {
	Name           string
	Email          string
	Language       string
	EmailConfirmed bool
}

type RegistrationDeps struct {
	Accounts NewAccounts
	Password PasswordHasher
	Jobs     ConfirmationJobs
	Tokens   RandomTokens
	Store    EmailTokenStore
	Mailer   ConfirmationMailer
	Tx       Transactor
	Now      func() time.Time
}

type Registrations struct {
	d RegistrationDeps
}

func NewRegistrations(d RegistrationDeps) *Registrations {
	return &Registrations{d: d}
}

// Register creates the account and the email job in one transaction: there is no account
// without an email, and no email for an account that was not created.
func (r *Registrations) Register(ctx context.Context, reg domain.Registration) (userID string, err error) {
	hash := r.d.Password.Hash(reg.Password)
	err = r.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		userID, err = r.d.Accounts.Create(ctx, reg, hash)
		if err != nil {
			return err
		}
		_, err = r.d.Jobs.Request(ctx, userID, resendInterval)
		return err
	})
	if err != nil {
		return "", err
	}
	return userID, nil
}

func (r *Registrations) ResendConfirmation(ctx context.Context, userID string) (wait time.Duration, err error) {
	err = r.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		c, found, err := r.d.Accounts.Contact(ctx, userID)
		if err != nil {
			return err
		}
		if !found {
			return domain.ErrAccountNotFound
		}
		if c.EmailConfirmed {
			return domain.ErrEmailAlreadyConfirmed
		}
		wait, err = r.d.Jobs.Request(ctx, userID, resendInterval)
		return err
	})
	return wait, err
}

func (r *Registrations) ConfirmEmail(ctx context.Context, token string) error {
	return r.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		userID, ok, err := r.d.Store.Use(ctx, r.d.Tokens.Hash(token), r.d.Now())
		if err != nil {
			return err
		}
		if !ok {
			return domain.ErrInvalidEmailToken
		}
		return r.d.Accounts.ConfirmEmail(ctx, userID)
	})
}

// SendConfirmation runs in the worker. The token is created here and not at the
// registration, so it is never stored in the job.
func (r *Registrations) SendConfirmation(ctx context.Context, userID string) error {
	c, found, err := r.d.Accounts.Contact(ctx, userID)
	if err != nil {
		return err
	}
	if !found || c.EmailConfirmed {
		return nil
	}
	token, hash := r.d.Tokens.New()
	err = r.d.Tx.WithinTx(ctx, func(ctx context.Context) error {
		return r.d.Store.Replace(ctx, userID, hash, r.d.Now().Add(emailTokenTTL))
	})
	if err != nil {
		return err
	}
	return r.d.Mailer.SendConfirmation(ctx, c, token)
}
