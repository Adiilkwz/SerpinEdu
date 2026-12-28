package http

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/httpserver"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/user/internal/domain"
)

type fakeUseCases struct {
	user domain.User
	err  error
}

func (f fakeUseCases) ByID(context.Context, string) (domain.User, error) {
	return f.user, f.err
}

func getMe(uc UseCases, principal *httpserver.Principal) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	if principal != nil {
		req = req.WithContext(httpserver.WithPrincipal(req.Context(), *principal))
	}
	rec := httptest.NewRecorder()
	NewHandler(uc, slog.New(slog.NewTextHandler(io.Discard, nil))).GetCurrentUser(rec, req)
	return rec
}

func TestGetCurrentUserErrors(t *testing.T) {
	principal := &httpserver.Principal{UserID: "id", Role: domain.RoleStudent}
	tests := []struct {
		name       string
		uc         fakeUseCases
		principal  *httpserver.Principal
		wantStatus int
		wantCode   string
	}{
		{"without a user in the request", fakeUseCases{}, nil, http.StatusUnauthorized, httpserver.CodeUnauthorized},
		{"account no longer exists", fakeUseCases{err: domain.ErrNotFound}, principal, http.StatusUnauthorized, httpserver.CodeUnauthorized},
		{"database error", fakeUseCases{err: errors.New("secret detail")}, principal, http.StatusInternalServerError, httpserver.CodeInternalError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := getMe(tt.uc, tt.principal)
			if rec.Code != tt.wantStatus || !strings.Contains(rec.Body.String(), `"`+tt.wantCode+`"`) {
				t.Errorf("got %d %s, want %d %s", rec.Code, rec.Body, tt.wantStatus, tt.wantCode)
			}
			if strings.Contains(rec.Body.String(), "secret detail") {
				t.Errorf("the response shows an internal error: %s", rec.Body)
			}
		})
	}
}
