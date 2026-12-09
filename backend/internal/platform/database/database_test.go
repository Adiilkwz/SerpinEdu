package database

import (
	"net/url"
	"testing"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/config"
)

func TestConnString(t *testing.T) {
	cfg := config.Postgres{Host: "postgres", Port: 5432, DB: "serpinedu", User: "serpinedu", Password: "change_me"}

	got := ConnString(cfg)
	want := "postgres://serpinedu:change_me@postgres:5432/serpinedu?sslmode=disable"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestConnStringEscapesPassword(t *testing.T) {
	cfg := config.Postgres{Host: "localhost", Port: 5432, DB: "serpinedu", User: "serpinedu", Password: "p@ss:w/rd?#"}

	u, err := url.Parse(ConnString(cfg))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if pw, _ := u.User.Password(); pw != cfg.Password {
		t.Errorf("password %q, want %q", pw, cfg.Password)
	}
	if u.Hostname() != "localhost" || u.Path != "/serpinedu" {
		t.Errorf("unexpected URL %q", u)
	}
}
