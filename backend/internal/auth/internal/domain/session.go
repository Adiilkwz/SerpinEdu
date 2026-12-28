package domain

import (
	"errors"
	"time"
)

var (
	// ErrInvalidCredentials does not say which field is wrong (FR-ACC-03).
	ErrInvalidCredentials  = errors.New("wrong email or password")
	ErrInvalidRefreshToken = errors.New("refresh token is missing, expired or revoked")
)

type Account struct {
	UserID string
	Role   string
}

type Session struct {
	Account
	AccessToken      string
	AccessExpiresIn  time.Duration
	RefreshToken     string
	RefreshExpiresIn time.Duration
}
