package domain

import "errors"

const (
	RoleStudent       = "student"
	RoleAuthor        = "author"
	RoleAdministrator = "administrator"
)

// ErrNotFound means that there is no user with the ID.
var ErrNotFound = errors.New("user not found")

type User struct {
	ID                string
	Name              string
	Email             string
	Role              string
	EmailConfirmed    bool
	InterfaceLanguage string
	TimeZone          string
}
