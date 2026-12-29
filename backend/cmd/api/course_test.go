package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/auth/authtest"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/user"
)

// anyID is a well-formed ID of a course, module or lesson that does not exist.
const anyID = "11111111-1111-1111-1111-111111111111"

// authorRoutes are all routes of the authoring endpoints; in the contract each has
// security [bearerAuth] and x-roles [author].
var authorRoutes = []struct{ method, path string }{
	{http.MethodPost, "/author/courses"},
	{http.MethodGet, "/author/courses/" + anyID},
	{http.MethodPatch, "/author/courses/" + anyID},
	{http.MethodPut, "/author/courses/" + anyID + "/cover"},
	{http.MethodPost, "/author/courses/" + anyID + "/modules"},
	{http.MethodPut, "/author/courses/" + anyID + "/structure"},
	{http.MethodPost, "/author/courses/" + anyID + "/submit"},
	{http.MethodPatch, "/author/modules/" + anyID},
	{http.MethodDelete, "/author/modules/" + anyID},
	{http.MethodPost, "/author/modules/" + anyID + "/lessons"},
	{http.MethodPatch, "/author/lessons/" + anyID},
	{http.MethodDelete, "/author/lessons/" + anyID},
}

func (a *api) send(method, path, body, authorization string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body))
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, req)
	return rec
}

// addSecondAuthor adds an author with another email than addUser gives.
func (a *api) addSecondAuthor(t *testing.T) string {
	t.Helper()
	var id string
	err := a.pool.QueryRow(context.Background(), `
		INSERT INTO users (name, email, password_hash, role, interface_language, time_zone)
		VALUES ('Second Author', 'author2@example.com', 'not-a-real-hash', 'author', 'en', 'Asia/Almaty')
		RETURNING id`).Scan(&id)
	if err != nil {
		t.Fatalf("add user: %v", err)
	}
	return id
}

func TestNFRSEC03_AuthorRoutesNeedLogin(t *testing.T) {
	a := newAPI(t)
	for _, r := range authorRoutes {
		t.Run(r.method+" "+r.path, func(t *testing.T) {
			rec := a.send(r.method, r.path, "{}", "")
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("status %d, want 401 (%s)", rec.Code, rec.Body)
			}
			if code := errorCode(t, rec); code != "unauthorized" {
				t.Errorf("code %q, want unauthorized", code)
			}
		})
	}
}

func TestNFRSEC03_AuthorRoutesRefuseOtherRoles(t *testing.T) {
	a := newAPI(t)
	for _, role := range []string{user.RoleStudent, user.RoleAdministrator} {
		bearer := authtest.Bearer(t, a.jwt, a.addUser(t, role), role)
		for _, r := range authorRoutes {
			t.Run(role+" "+r.method+" "+r.path, func(t *testing.T) {
				rec := a.send(r.method, r.path, "{}", bearer)
				if rec.Code != http.StatusForbidden {
					t.Fatalf("status %d, want 403 (%s)", rec.Code, rec.Body)
				}
				if code := errorCode(t, rec); code != "forbidden" {
					t.Errorf("code %q, want forbidden", code)
				}
			})
		}
	}
}

// The token tells the handlers who the author is: a course belongs to the author who
// created it, and another author gets 403 (only the author of the course can open it).
func TestFRAUT01_AuthorOfTheTokenOwnsTheCourse(t *testing.T) {
	a := newAPI(t)
	owner := authtest.Bearer(t, a.jwt, a.addUser(t, user.RoleAuthor), user.RoleAuthor)

	rec := a.send(http.MethodPost, "/author/courses", `{"title":"Go basics","category":"programming"}`, owner)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: status %d, want 201 (%s)", rec.Code, rec.Body)
	}
	var created struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil || created.ID == "" {
		t.Fatalf("create: no course ID in %s (%v)", rec.Body, err)
	}

	if rec := a.send(http.MethodGet, "/author/courses/"+created.ID, "", owner); rec.Code != http.StatusOK {
		t.Errorf("owner: status %d, want 200 (%s)", rec.Code, rec.Body)
	}

	// The same author ID in a token with another key is not accepted.
	otherKey := a.jwt
	otherKey.Secret = "another-secret-of-32-characters!"

	other := a.addSecondAuthor(t)
	tests := map[string]struct {
		authorization string
		status        int
		code          string
	}{
		"another author":         {authtest.Bearer(t, a.jwt, other, user.RoleAuthor), http.StatusForbidden, "forbidden"},
		"token with another key": {authtest.Bearer(t, otherKey, other, user.RoleAuthor), http.StatusUnauthorized, "unauthorized"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			rec := a.send(http.MethodGet, "/author/courses/"+created.ID, "", tc.authorization)
			if rec.Code != tc.status {
				t.Fatalf("status %d, want %d (%s)", rec.Code, tc.status, rec.Body)
			}
			if code := errorCode(t, rec); code != tc.code {
				t.Errorf("code %q, want %q", code, tc.code)
			}
		})
	}
}

// The catalog is open to guests; a token is not read, so even a broken one is ignored.
func TestFRCAT01_CatalogIsPublic(t *testing.T) {
	a := newAPI(t)
	for _, path := range []string{"/categories", "/courses"} {
		for name, authorization := range map[string]string{"no token": "", "not a token": "Bearer abc"} {
			t.Run(path+" "+name, func(t *testing.T) {
				if rec := a.get(path, authorization); rec.Code != http.StatusOK {
					t.Errorf("status %d, want 200 (%s)", rec.Code, rec.Body)
				}
			})
		}
	}
}
