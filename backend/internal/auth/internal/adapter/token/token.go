package token

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/auth/internal/domain"
)

var signingMethod = jwt.SigningMethodHS256

type claims struct {
	jwt.RegisteredClaims
	Role string `json:"role"`
}

type Access = domain.Account

// Manager issues and checks access tokens.
type Manager struct {
	secret []byte
	ttl    time.Duration
	now    func() time.Time
}

func NewManager(secret string, ttl time.Duration, now func() time.Time) *Manager {
	return &Manager{secret: []byte(secret), ttl: ttl, now: now}
}

func (m *Manager) Issue(a Access) (string, error) {
	if a.UserID == "" || a.Role == "" {
		return "", errors.New("token: the user ID and the role are required")
	}
	now := m.now()
	signed, err := jwt.NewWithClaims(signingMethod, claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   a.UserID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(m.ttl)),
		},
		Role: a.Role,
	}).SignedString(m.secret)
	if err != nil {
		return "", fmt.Errorf("token: sign: %w", err)
	}
	return signed, nil
}

func (m *Manager) Check(signed string) (Access, error) {
	var c claims
	_, err := jwt.ParseWithClaims(signed, &c,
		func(*jwt.Token) (any, error) { return m.secret, nil },
		jwt.WithValidMethods([]string{signingMethod.Alg()}),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(m.now),
	)
	if err != nil {
		return Access{}, fmt.Errorf("token: %w", err)
	}
	if c.Subject == "" || c.Role == "" {
		return Access{}, errors.New("token: the user ID or the role is missing")
	}
	return Access{UserID: c.Subject, Role: c.Role}, nil
}
