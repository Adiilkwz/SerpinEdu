package http

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/auth/internal/domain"
)

type fakeUseCases struct{ err error }

func (f fakeUseCases) LogIn(context.Context, string, string) (domain.Session, error) {
	return domain.Session{RefreshToken: "token"}, f.err
}
func (f fakeUseCases) Refresh(context.Context, string) (domain.Session, error) {
	return domain.Session{RefreshToken: "token"}, f.err
}
func (f fakeUseCases) LogOut(context.Context, string) error { return f.err }

func TestNFRSEC07_CookieIsSecureInDeployedEnvironment(t *testing.T) {
	h := NewHandler(fakeUseCases{}, nil, true, slog.New(slog.DiscardHandler))
	for name, handle := range map[string]http.HandlerFunc{"refresh": h.Refresh, "logout": h.LogOut} {
		rec := httptest.NewRecorder()
		handle(rec, httptest.NewRequest(http.MethodPost, "/", nil))
		if cookies := rec.Result().Cookies(); len(cookies) != 1 || !cookies[0].Secure {
			t.Errorf("%s: cookies %v, want one with Secure", name, cookies)
		}
	}
}

func TestUnexpectedErrorsAreNotShown(t *testing.T) {
	h := NewHandler(fakeUseCases{err: errors.New("secret detail")}, nil, false, slog.New(slog.DiscardHandler))
	for name, handle := range map[string]http.HandlerFunc{"login": h.LogIn, "refresh": h.Refresh, "logout": h.LogOut} {
		rec := httptest.NewRecorder()
		handle(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"email":"a@example.com","password":"x"}`)))
		if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "secret detail") {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body)
		}
	}
}
