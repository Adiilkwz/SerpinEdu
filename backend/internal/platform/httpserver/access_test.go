package httpserver

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

// fakeAuth knows the tokens in the map; every other token is invalid.
type fakeAuth map[string]Principal

func (f fakeAuth) Authenticate(token string) (Principal, error) {
	p, ok := f[token]
	if !ok {
		return Principal{}, errors.New("invalid token")
	}
	return p, nil
}

var testAuth = fakeAuth{
	"student-token": {UserID: "student-id", Role: "student"},
	"author-token":  {UserID: "author-id", Role: "author"},
}

func request(t *testing.T, access Access, headers ...string) (rec *httptest.ResponseRecorder, userID string, called bool) {
	t.Helper()
	router := NewRouter(testAuth)
	router.HandleFunc(http.MethodGet, "/route", access, func(w http.ResponseWriter, r *http.Request) {
		called = true
		userID, _ = CurrentUserID(r)
		w.WriteHeader(http.StatusNoContent)
	})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/route", nil)
	for _, h := range headers {
		req.Header.Add("Authorization", h)
	}
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec, userID, called
}

func TestFRACC05_AccessOfRoutes(t *testing.T) {
	const (
		ok           = http.StatusNoContent
		unauthorized = http.StatusUnauthorized
		forbidden    = http.StatusForbidden
	)
	tests := []struct {
		name       string
		access     Access
		header     string // empty: no header
		wantStatus int
		wantUser   string
	}{
		{"public without a token", Public(), "", ok, ""},
		{"public does not read the token", Public(), "Bearer wrong", ok, ""},

		{"optional without a token is a guest", OptionalUser(), "", ok, ""},
		{"optional with a token", OptionalUser(), "Bearer student-token", ok, "student-id"},
		{"optional with an invalid token", OptionalUser(), "Bearer wrong", unauthorized, ""},

		{"role without a token", Roles("author"), "", unauthorized, ""},
		{"role with an invalid token", Roles("author"), "Bearer wrong", unauthorized, ""},
		{"role that is not permitted", Roles("author"), "Bearer student-token", forbidden, ""},
		{"permitted role", Roles("author"), "Bearer author-token", ok, "author-id"},
		{"one of several permitted roles", Roles("student", "author"), "Bearer student-token", ok, "student-id"},

		{"scheme in lower case", Roles("author"), "bearer author-token", ok, "author-id"},
		{"another scheme", Roles("author"), "Basic author-token", unauthorized, ""},
		{"token without a scheme", Roles("author"), "author-token", unauthorized, ""},
		{"scheme without a token", Roles("author"), "Bearer ", unauthorized, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var headers []string
			if tt.header != "" {
				headers = []string{tt.header}
			}
			rec, userID, called := request(t, tt.access, headers...)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status %d, want %d", rec.Code, tt.wantStatus)
			}
			if called != (tt.wantStatus == ok) {
				t.Errorf("handler called: %v", called)
			}
			if userID != tt.wantUser {
				t.Errorf("user %q, want %q", userID, tt.wantUser)
			}
			switch tt.wantStatus {
			case unauthorized:
				if e := decodeError(t, rec); e.Code != CodeUnauthorized {
					t.Errorf("code %q", e.Code)
				}
			case forbidden:
				if e := decodeError(t, rec); e.Code != CodeForbidden {
					t.Errorf("code %q", e.Code)
				}
			}
		})
	}
}

func TestAccessRefusesTwoAuthorizationHeaders(t *testing.T) {
	rec, _, called := request(t, Roles("author"), "Bearer author-token", "Bearer student-token")

	if rec.Code != http.StatusUnauthorized || called {
		t.Errorf("status %d, handler called: %v; want 401 without a call", rec.Code, called)
	}
}

func TestRouterRefusesRouteWithoutValidAccess(t *testing.T) {
	tests := []struct {
		name   string
		auth   Authenticator
		access Access
	}{
		{"access not declared", testAuth, Access{}},
		{"no roles", testAuth, Roles()},
		{"empty role", testAuth, Roles("author", "")},
		{"roles without an authenticator", nil, Roles("author")},
		{"optional user without an authenticator", nil, OptionalUser()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("expected a panic when the route is registered")
				}
			}()
			NewRouter(tt.auth).HandleFunc(http.MethodGet, "/route", tt.access, func(http.ResponseWriter, *http.Request) {})
		})
	}
}
