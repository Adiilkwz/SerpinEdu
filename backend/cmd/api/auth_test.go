package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/auth"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/user"
)

const testPassword = "a long test password"

func (a *api) addUserWithPassword(t *testing.T, role string) string {
	t.Helper()
	id := a.addUser(t, role)
	_, err := a.pool.Exec(context.Background(),
		"UPDATE users SET password_hash = $2 WHERE id = $1", id, auth.HashPassword(testPassword))
	if err != nil {
		t.Fatalf("set password: %v", err)
	}
	return id
}

func (a *api) post(path, body string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/api/v1"+path, strings.NewReader(body))
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, req)
	return rec
}

func (a *api) logIn(t *testing.T, role string) (accessToken string, cookie *http.Cookie) {
	t.Helper()
	rec := a.post("/auth/login", `{"email":"`+role+`@example.com","password":"`+testPassword+`"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("log in: status %d (%s)", rec.Code, rec.Body)
	}
	return readSession(t, rec)
}

func readSession(t *testing.T, rec *httptest.ResponseRecorder) (accessToken string, cookie *http.Cookie) {
	t.Helper()
	var body struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("the response is not JSON: %v", err)
	}
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("%d cookies, want 1", len(cookies))
	}
	return body.AccessToken, cookies[0]
}

func wantError(t *testing.T, rec *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status %d, want %d (%s)", rec.Code, status, rec.Body)
	}
	if got := errorCode(t, rec); got != code {
		t.Errorf("code %q, want %q", got, code)
	}
	if len(rec.Result().Cookies()) != 0 {
		t.Errorf("an error response sets a cookie")
	}
}

func TestFRACC03_LogIn(t *testing.T) {
	a := newAPI(t)
	id := a.addUserWithPassword(t, user.RoleAuthor)

	rec := a.post("/auth/login", `{"email":" Author@Example.com ","password":"`+testPassword+`"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d (%s)", rec.Code, rec.Body)
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("the response is not JSON: %v", err)
	}
	u, _ := got["user"].(map[string]any)
	if len(got) != 3 || got["access_token_expires_in"] != 900.0 || len(u) != 2 || u["id"] != id || u["role"] != "author" {
		t.Errorf("response %v", got)
	}

	accessToken, cookie := readSession(t, rec)
	if cookie.Name != "refresh_token" || cookie.Path != "/api/v1/auth" || !cookie.HttpOnly ||
		cookie.SameSite != http.SameSiteStrictMode || cookie.MaxAge != 2592000 || cookie.Secure {
		t.Errorf("cookie %v differs from ADR-0009", cookie)
	}
	if strings.Contains(rec.Body.String(), cookie.Value) {
		t.Error("the refresh token is in the response body")
	}
	if me := a.get("/me", "Bearer "+accessToken); me.Code != http.StatusOK {
		t.Errorf("GET /me with the new token: %d", me.Code)
	}

	var stored string
	if err := a.pool.QueryRow(context.Background(), "SELECT token_hash FROM refresh_tokens").Scan(&stored); err != nil {
		t.Fatalf("read the stored token: %v", err)
	}
	if stored == cookie.Value {
		t.Error("the refresh token is stored without hashing")
	}
}

func TestFRACC03_LogInErrors(t *testing.T) {
	a := newAPI(t)
	a.addUserWithPassword(t, user.RoleStudent)

	wrongPassword := a.post("/auth/login", `{"email":"student@example.com","password":"wrong"}`)
	wantError(t, wrongPassword, http.StatusUnauthorized, "invalid_credentials")
	unknownEmail := a.post("/auth/login", `{"email":"nobody@example.com","password":"wrong"}`)
	wantError(t, unknownEmail, http.StatusUnauthorized, "invalid_credentials")
	if wrongPassword.Body.String() != unknownEmail.Body.String() {
		t.Error("the responses for a wrong password and an unknown email differ")
	}

	for name, body := range map[string]string{
		"empty body":         "",
		"not JSON":           "email=student@example.com",
		"no email":           `{"password":"x"}`,
		"no password":        `{"email":"student@example.com"}`,
		"zero byte in email": `{"email":"a\u0000@example.com","password":"x"}`,
		"too large":          `{"email":"` + strings.Repeat("a", 20000) + `","password":"x"}`,
	} {
		t.Run(name, func(t *testing.T) {
			wantError(t, a.post("/auth/login", body), http.StatusBadRequest, "validation_error")
		})
	}
}

func TestNFRSEC02_RefreshReplacesToken(t *testing.T) {
	a := newAPI(t)
	a.addUserWithPassword(t, user.RoleStudent)
	_, first := a.logIn(t, user.RoleStudent)

	rec := a.post("/auth/refresh", "", first)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d (%s)", rec.Code, rec.Body)
	}
	accessToken, second := readSession(t, rec)
	if second.Value == first.Value {
		t.Error("the refresh token was not replaced")
	}
	if me := a.get("/me", "Bearer "+accessToken); me.Code != http.StatusOK {
		t.Errorf("GET /me with the new token: %d", me.Code)
	}

	wantError(t, a.post("/auth/refresh", "", first), http.StatusUnauthorized, "invalid_refresh_token")
	if again := a.post("/auth/refresh", "", second); again.Code != http.StatusOK {
		t.Errorf("the new token: status %d", again.Code)
	}
}

func TestRefreshInvalidTokens(t *testing.T) {
	a := newAPI(t)
	a.addUserWithPassword(t, user.RoleStudent)
	_, cookie := a.logIn(t, user.RoleStudent)

	wantError(t, a.post("/auth/refresh", ""), http.StatusUnauthorized, "invalid_refresh_token")
	wantError(t, a.post("/auth/refresh", "", &http.Cookie{Name: "refresh_token", Value: "unknown"}),
		http.StatusUnauthorized, "invalid_refresh_token")

	if _, err := a.pool.Exec(context.Background(), "UPDATE refresh_tokens SET expires_at = $1", time.Now().Add(-time.Second)); err != nil {
		t.Fatalf("expire the token: %v", err)
	}
	wantError(t, a.post("/auth/refresh", "", cookie), http.StatusUnauthorized, "invalid_refresh_token")
}

func TestParallelRefreshWithOneTokenSucceedsOnce(t *testing.T) {
	a := newAPI(t)
	a.addUserWithPassword(t, user.RoleStudent)
	_, cookie := a.logIn(t, user.RoleStudent)

	const requests = 8
	codes := make([]int, requests)
	var wg sync.WaitGroup
	for i := range requests {
		wg.Go(func() { codes[i] = a.post("/auth/refresh", "", cookie).Code })
	}
	wg.Wait()

	ok := 0
	for _, code := range codes {
		switch code {
		case http.StatusOK:
			ok++
		case http.StatusUnauthorized:
		default:
			t.Errorf("status %d", code)
		}
	}
	if ok != 1 {
		t.Errorf("%d of %d requests succeeded, want 1", ok, requests)
	}
}

func TestFRACC03_LogOutEndsOnlyThisSession(t *testing.T) {
	a := newAPI(t)
	a.addUserWithPassword(t, user.RoleStudent)
	_, laptop := a.logIn(t, user.RoleStudent)
	_, phone := a.logIn(t, user.RoleStudent)

	rec := a.post("/auth/logout", "", laptop)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status %d (%s)", rec.Code, rec.Body)
	}
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Value != "" || cookies[0].MaxAge != -1 || cookies[0].Path != "/api/v1/auth" {
		t.Errorf("the cookie is not cleared: %v", cookies)
	}

	wantError(t, a.post("/auth/refresh", "", laptop), http.StatusUnauthorized, "invalid_refresh_token")
	wantError(t, a.post("/auth/logout", "", laptop), http.StatusUnauthorized, "invalid_refresh_token")
	if other := a.post("/auth/refresh", "", phone); other.Code != http.StatusOK {
		t.Errorf("the session on the other device: status %d", other.Code)
	}
}
