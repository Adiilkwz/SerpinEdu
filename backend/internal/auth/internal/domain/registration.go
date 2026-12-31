package domain

import (
	"errors"
	"net/mail"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var (
	ErrEmailTaken            = errors.New("email is already registered")
	ErrEmailAlreadyConfirmed = errors.New("email is already confirmed")
	ErrAccountNotFound       = errors.New("account not found")
	ErrInvalidEmailToken     = errors.New("email token is invalid, used or expired")
)

const (
	maxNameLength     = 100
	maxEmailLength    = 254
	minPasswordLength = 8
	maxPasswordLength = 128
)

const (
	LanguageEnglish = "en"
	LanguageRussian = "ru"
)

type Registration struct {
	Name              string
	Email             string
	Password          string
	InterfaceLanguage string
	TimeZone          string
}

// FieldError uses the field codes of the API contract.
type FieldError struct {
	Field string
	Code  string
}

// Normalize removes spaces around the name and the email. The password stays as it is.
func (r *Registration) Normalize() {
	r.Name = strings.TrimSpace(r.Name)
	r.Email = strings.TrimSpace(r.Email)
}

func (r Registration) Validate() []FieldError {
	var errs []FieldError
	check := func(field, code string) {
		if code != "" {
			errs = append(errs, FieldError{Field: field, Code: code})
		}
	}
	check("name", nameError(r.Name))
	check("email", emailError(r.Email))
	check("password", passwordError(r.Password))
	check("interface_language", languageError(r.InterfaceLanguage))
	check("time_zone", timeZoneError(r.TimeZone))
	return errs
}

func nameError(s string) string {
	switch {
	case s == "":
		return "required"
	case utf8.RuneCountInString(s) > maxNameLength:
		return "too_long"
	case strings.ContainsFunc(s, unicode.IsControl):
		return "invalid_format"
	}
	return ""
}

func emailError(s string) string {
	if s == "" {
		return "required"
	}
	if len(s) > maxEmailLength {
		return "too_long"
	}
	a, err := mail.ParseAddress(s)
	if err != nil || a.Address != s || strings.ContainsFunc(s, func(r rune) bool { return r > unicode.MaxASCII }) {
		return "invalid_format"
	}
	return ""
}

func passwordError(s string) string {
	switch n := utf8.RuneCountInString(s); {
	case n == 0:
		return "required"
	case n < minPasswordLength:
		return "too_short"
	case n > maxPasswordLength:
		return "too_long"
	}
	return ""
}

func languageError(s string) string {
	switch s {
	case "":
		return "required"
	case LanguageEnglish, LanguageRussian:
		return ""
	}
	return "invalid_value"
}

// timeZoneError refuses names that Go cannot load: streaks need the time zone (FR-GAM-04).
// "Local" would mean the time zone of the server.
func timeZoneError(s string) string {
	if s == "" {
		return "required"
	}
	if _, err := time.LoadLocation(s); err != nil || s == "Local" {
		return "invalid_value"
	}
	return ""
}
