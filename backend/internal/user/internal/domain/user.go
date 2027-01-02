package domain

import "errors"

const (
	RoleStudent       = "student"
	RoleAuthor        = "author"
	RoleAdministrator = "administrator"
)

// ErrNotFound means that there is no user with the ID.
var ErrNotFound = errors.New("user not found")

// ErrEmailTaken means that another account has the email, regardless of letter case.
var ErrEmailTaken = errors.New("email is already registered")

type User struct {
	ID                string
	Name              string
	Email             string
	Role              string
	EmailConfirmed    bool
	InterfaceLanguage string
	TimeZone          string
}

// Credentials are kept apart from User, so the password hash cannot get into a response.
type Credentials struct {
	UserID       string
	Role         string
	PasswordHash string
}

type NewUser struct {
	Name              string
	Email             string
	PasswordHash      string
	InterfaceLanguage string
	TimeZone          string
}
