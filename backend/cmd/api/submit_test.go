package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/auth/authtest"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/user"
)

// courseFixture is a course of an author, created through the API.
type courseFixture struct {
	a      *api
	bearer string
	id     string
}

func newCourse(t *testing.T, a *api, bearer string) courseFixture {
	t.Helper()
	rec := a.send(http.MethodPost, "/author/courses", `{"title":"Go basics","category":"programming"}`, bearer)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create course: status %d (%s)", rec.Code, rec.Body)
	}
	return courseFixture{a: a, bearer: bearer, id: readID(t, rec.Body.Bytes())}
}

func readID(t *testing.T, body []byte) string {
	t.Helper()
	var v struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(body, &v); err != nil || v.ID == "" {
		t.Fatalf("no ID in %s (%v)", body, err)
	}
	return v.ID
}

// fill sets every field that moderation needs and adds one module with one lesson. The
// cover is set in the database, because these tests have no object storage.
func (c courseFixture) fill(t *testing.T) {
	t.Helper()
	rec := c.a.send(http.MethodPatch, "/author/courses/"+c.id, `{
		"description": "Variables, functions and packages.", "level": "beginner", "language": "en",
		"target_audience": "Beginners", "price": {"amount": 0, "currency": "USD"}}`, c.bearer)
	if rec.Code != http.StatusOK {
		t.Fatalf("fill course: status %d (%s)", rec.Code, rec.Body)
	}
	if _, err := c.a.pool.Exec(context.Background(),
		`UPDATE courses SET cover_object_key = 'covers/test.png' WHERE id = $1`, c.id); err != nil {
		t.Fatalf("set cover: %v", err)
	}
	moduleID := c.addModule(t)
	rec = c.a.send(http.MethodPost, "/author/modules/"+moduleID+"/lessons",
		`{"title":"Hello","type":"text","text_content":"Hello, world."}`, c.bearer)
	if rec.Code != http.StatusCreated {
		t.Fatalf("add lesson: status %d (%s)", rec.Code, rec.Body)
	}
}

func (c courseFixture) addModule(t *testing.T) string {
	t.Helper()
	rec := c.a.send(http.MethodPost, "/author/courses/"+c.id+"/modules", `{"title":"Basics"}`, c.bearer)
	if rec.Code != http.StatusCreated {
		t.Fatalf("add module: status %d (%s)", rec.Code, rec.Body)
	}
	return readID(t, rec.Body.Bytes())
}

func (c courseFixture) submit() *httptest.ResponseRecorder {
	return c.a.send(http.MethodPost, "/author/courses/"+c.id+"/submit", "", c.bearer)
}

func TestFRAUT07_SubmitSendsTheCourseToModeration(t *testing.T) {
	a := newAPI(t)
	c := newCourse(t, a, authtest.Bearer(t, a.jwt, a.addUser(t, user.RoleAuthor), user.RoleAuthor))
	c.fill(t)

	rec := c.submit()
	if rec.Code != http.StatusOK {
		t.Fatalf("submit: status %d, want 200 (%s)", rec.Code, rec.Body)
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("the response is not JSON: %v", err)
	}
	if want := map[string]any{"course_id": c.id, "status": "pending_review"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}

	// A course pending review can be neither changed nor submitted again.
	for name, rec := range map[string]*httptest.ResponseRecorder{
		"change": a.send(http.MethodPatch, "/author/courses/"+c.id, `{"title":"New title"}`, c.bearer),
		"submit": c.submit(),
	} {
		if rec.Code != http.StatusConflict || errorCode(t, rec) != "course_not_editable" {
			t.Errorf("%s: status %d (%s), want 409 course_not_editable", name, rec.Code, rec.Body)
		}
	}
}

func TestFRAUT07_NotReadyCourseStaysADraft(t *testing.T) {
	a := newAPI(t)
	c := newCourse(t, a, authtest.Bearer(t, a.jwt, a.addUser(t, user.RoleAuthor), user.RoleAuthor))
	c.addModule(t)

	rec := c.submit()
	if rec.Code != http.StatusConflict {
		t.Fatalf("status %d, want 409 (%s)", rec.Code, rec.Body)
	}
	var body struct {
		Error struct {
			Code    string `json:"code"`
			Details []struct {
				Field string `json:"field"`
				Code  string `json:"code"`
			} `json:"details"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("the response is not JSON: %v", err)
	}
	var fields []string
	for _, d := range body.Error.Details {
		fields = append(fields, d.Field+" "+d.Code)
	}
	want := []string{
		"description required", "level required", "language required", "target_audience required",
		"price required", "cover required", "modules[0].lessons required",
	}
	if body.Error.Code != "course_not_ready" || !reflect.DeepEqual(fields, want) {
		t.Errorf("got %s %v, want course_not_ready %v", body.Error.Code, fields, want)
	}

	var status string
	if err := a.pool.QueryRow(context.Background(), `SELECT status FROM courses WHERE id = $1`, c.id).Scan(&status); err != nil {
		t.Fatalf("read status: %v", err)
	}
	if status != "draft" {
		t.Errorf("status %q, want draft", status)
	}
}

func TestFRAUT07_OnlyTheAuthorSubmits(t *testing.T) {
	a := newAPI(t)
	c := newCourse(t, a, authtest.Bearer(t, a.jwt, a.addUser(t, user.RoleAuthor), user.RoleAuthor))
	c.fill(t)

	other := authtest.Bearer(t, a.jwt, a.addSecondAuthor(t), user.RoleAuthor)
	rec := a.send(http.MethodPost, "/author/courses/"+c.id+"/submit", "", other)
	if rec.Code != http.StatusForbidden || errorCode(t, rec) != "forbidden" {
		t.Errorf("status %d (%s), want 403 forbidden", rec.Code, rec.Body)
	}
}
