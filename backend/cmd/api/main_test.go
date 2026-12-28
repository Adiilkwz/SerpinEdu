package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/auth/authtest"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/config"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/database/databasetest"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/storage"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/user"
)

type api struct {
	handler http.Handler
	pool    *pgxpool.Pool
	jwt     config.JWT
}

func newAPI(t *testing.T) *api {
	t.Helper()
	pool := databasetest.New(t)
	cfg := config.Config{JWT: authtest.Config()}
	// The client does not connect when it is created; the tests here do not upload files.
	files, err := storage.New(config.S3{
		Endpoint: "http://storage.invalid:9000", PublicURL: "http://localhost:9000",
		AccessKey: "test", SecretKey: "test", Bucket: "test", Region: "us-east-1",
	})
	if err != nil {
		t.Fatalf("storage: %v", err)
	}
	return &api{handler: newRouter(cfg, pool, files, slog.New(slog.DiscardHandler)), pool: pool, jwt: cfg.JWT}
}

func (a *api) addUser(t *testing.T, role string) string {
	t.Helper()
	var id string
	err := a.pool.QueryRow(context.Background(), `
		INSERT INTO users (name, email, password_hash, role, interface_language, time_zone)
		VALUES ('Test User', $1 || '@example.com', 'not-a-real-hash', $1, 'en', 'Asia/Almaty')
		RETURNING id`, role).Scan(&id)
	if err != nil {
		t.Fatalf("add user: %v", err)
	}
	return id
}

func (a *api) get(path, authorization string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/api/v1"+path, nil)
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, req)
	return rec
}

func errorCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("the response is not JSON: %v (%s)", err, rec.Body)
	}
	return body.Error.Code
}

func TestHealthIsPublic(t *testing.T) {
	if rec := newAPI(t).get("/health", ""); rec.Code != http.StatusOK {
		t.Errorf("status %d, want 200 (%s)", rec.Code, rec.Body)
	}
}

func TestFRACC05_CurrentUserForEveryRole(t *testing.T) {
	a := newAPI(t)
	for _, role := range []string{user.RoleStudent, user.RoleAuthor, user.RoleAdministrator} {
		t.Run(role, func(t *testing.T) {
			id := a.addUser(t, role)

			rec := a.get("/me", authtest.Bearer(t, a.jwt, id, role))
			if rec.Code != http.StatusOK {
				t.Fatalf("status %d, want 200 (%s)", rec.Code, rec.Body)
			}
			var got map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("the response is not JSON: %v", err)
			}
			want := map[string]any{
				"id": id, "name": "Test User", "email": role + "@example.com", "role": role,
				"email_confirmed": false, "interface_language": "en", "time_zone": "Asia/Almaty",
			}
			if !maps.Equal(got, want) {
				t.Errorf("got %v, want %v", got, want)
			}
		})
	}
}

func TestNFRSEC03_CurrentUserNeedsValidToken(t *testing.T) {
	a := newAPI(t)
	id := a.addUser(t, user.RoleStudent)

	expired := a.jwt
	expired.AccessTTL = -time.Minute
	otherKey := a.jwt
	otherKey.Secret = "another-secret-of-32-characters!"

	tests := map[string]string{
		"no token":                  "",
		"not a token":               "Bearer abc",
		"expired token":             authtest.Bearer(t, expired, id, user.RoleStudent),
		"token with another key":    authtest.Bearer(t, otherKey, id, user.RoleStudent),
		"account that is not there": authtest.Bearer(t, a.jwt, "00000000-0000-0000-0000-000000000000", user.RoleStudent),
	}
	for name, authorization := range tests {
		t.Run(name, func(t *testing.T) {
			rec := a.get("/me", authorization)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("status %d, want 401 (%s)", rec.Code, rec.Body)
			}
			if code := errorCode(t, rec); code != "unauthorized" {
				t.Errorf("code %q, want unauthorized", code)
			}
		})
	}
}

func TestNFRSEC03_CurrentUserRefusesUnknownRole(t *testing.T) {
	a := newAPI(t)
	id := a.addUser(t, user.RoleStudent)

	rec := a.get("/me", authtest.Bearer(t, a.jwt, id, "guest"))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status %d, want 403 (%s)", rec.Code, rec.Body)
	}
	if code := errorCode(t, rec); code != "forbidden" {
		t.Errorf("code %q, want forbidden", code)
	}
}
