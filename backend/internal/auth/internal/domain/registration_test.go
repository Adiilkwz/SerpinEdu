package domain

import (
	"slices"
	"strings"
	"testing"
)

func validRegistration() Registration {
	return Registration{
		Name: "Test Student", Email: "student@example.com", Password: "12345678",
		InterfaceLanguage: "en", TimeZone: "Asia/Almaty",
	}
}

func TestFRACC01_ValidRegistration(t *testing.T) {
	r := validRegistration()
	r.Name, r.Email = "  Әлия Сүлейменова ", " student@example.com\n"
	r.Password = strings.Repeat("ж", 128)
	r.Normalize()
	if errs := r.Validate(); errs != nil {
		t.Errorf("errors %v", errs)
	}
	if r.Name != "Әлия Сүлейменова" || r.Email != "student@example.com" {
		t.Errorf("not normalized: %+v", r)
	}
}

func TestFRACC01_InvalidFields(t *testing.T) {
	tests := []struct {
		name   string
		change func(r *Registration)
		want   FieldError
	}{
		{"no name", func(r *Registration) { r.Name = "" }, FieldError{"name", "required"}},
		{"long name", func(r *Registration) { r.Name = strings.Repeat("ж", 101) }, FieldError{"name", "too_long"}},
		{"line break in the name", func(r *Registration) { r.Name = "a\nb" }, FieldError{"name", "invalid_format"}},
		{"no email", func(r *Registration) { r.Email = "" }, FieldError{"email", "required"}},
		{"email without a domain", func(r *Registration) { r.Email = "student" }, FieldError{"email", "invalid_format"}},
		{"email with a name", func(r *Registration) { r.Email = "A <a@example.com>" }, FieldError{"email", "invalid_format"}},
		{"Cyrillic email", func(r *Registration) { r.Email = "студент@example.com" }, FieldError{"email", "invalid_format"}},
		{"long email", func(r *Registration) { r.Email = strings.Repeat("a", 250) + "@example.com" }, FieldError{"email", "too_long"}},
		{"no password", func(r *Registration) { r.Password = "" }, FieldError{"password", "required"}},
		{"7 characters", func(r *Registration) { r.Password = "жжжжжжж" }, FieldError{"password", "too_short"}},
		{"129 characters", func(r *Registration) { r.Password = strings.Repeat("a", 129) }, FieldError{"password", "too_long"}},
		{"no language", func(r *Registration) { r.InterfaceLanguage = "" }, FieldError{"interface_language", "required"}},
		{"unknown language", func(r *Registration) { r.InterfaceLanguage = "kk" }, FieldError{"interface_language", "invalid_value"}},
		{"no time zone", func(r *Registration) { r.TimeZone = "" }, FieldError{"time_zone", "required"}},
		{"unknown time zone", func(r *Registration) { r.TimeZone = "Asia/Atlantis" }, FieldError{"time_zone", "invalid_value"}},
		{"time zone of the server", func(r *Registration) { r.TimeZone = "Local" }, FieldError{"time_zone", "invalid_value"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := validRegistration()
			tt.change(&r)
			if got := r.Validate(); !slices.Equal(got, []FieldError{tt.want}) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
	if got := (Registration{}).Validate(); len(got) != 5 {
		t.Errorf("empty request: %d errors, want one for every field", len(got))
	}
}
