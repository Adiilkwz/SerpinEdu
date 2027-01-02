package main

import (
	"context"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/auth/authtest"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/user"
)

// publish submits a filled course and approves it as an administrator of its own, so a
// test can still add the administrator of addUser.
func (c courseFixture) publish(t *testing.T) {
	t.Helper()
	expect(t, "submit", c.submit(), http.StatusOK)
	var adminID string
	err := c.a.pool.QueryRow(context.Background(), `
		INSERT INTO users (name, email, password_hash, role, interface_language, time_zone)
		VALUES ('Moderator', 'moderator-' || gen_random_uuid() || '@example.com', 'not-a-real-hash',
		        'administrator', 'en', 'Asia/Almaty')
		RETURNING id`).Scan(&adminID)
	if err != nil {
		t.Fatalf("add moderator: %v", err)
	}
	admin := authtest.Bearer(t, c.a.jwt, adminID, user.RoleAdministrator)
	expect(t, "approve", c.a.send(http.MethodPost, "/admin/courses/"+c.id+"/moderation", `{"decision":"approve"}`, admin),
		http.StatusOK)
}

func TestFRCAT05_PageOfAPublishedCourse(t *testing.T) {
	a := newAPI(t)
	authorID := a.addUser(t, user.RoleAuthor)
	c := newCourse(t, a, authtest.Bearer(t, a.jwt, authorID, user.RoleAuthor))
	c.fill(t)
	second := c.addModule(t)
	expect(t, "add video lesson", a.send(http.MethodPost, "/author/modules/"+second+"/lessons",
		`{"title":"Packages","type":"video","video_url":"https://youtu.be/abc"}`, c.bearer), http.StatusCreated)
	c.publish(t)

	page := expect(t, "page", a.get("/courses/"+c.id, ""), http.StatusOK)

	keys := make([]string, 0, len(page))
	for k := range page {
		keys = append(keys, k)
	}
	for _, k := range []string{"id", "title", "description", "category", "level", "language", "target_audience",
		"price", "rating", "students_count", "author", "cover_url", "modules", "enrollment"} {
		if _, ok := page[k]; !ok {
			t.Errorf("field %q is missing; got %v", k, keys)
		}
	}
	if len(page) != 14 {
		t.Errorf("%d fields, want the 14 of CourseDetails: %v", len(page), keys)
	}
	want := map[string]any{
		"id": c.id, "title": "Go basics", "description": "Variables, functions and packages.",
		"category": "programming", "level": "beginner", "language": "en", "target_audience": "Beginners",
		"price":          map[string]any{"amount": 0.0, "currency": "USD"},
		"rating":         map[string]any{"average": nil, "count": 0.0},
		"students_count": 0.0,
		"author":         map[string]any{"id": authorID, "name": "Test User"},
		"enrollment":     nil,
	}
	for k, v := range want {
		if !reflect.DeepEqual(page[k], v) {
			t.Errorf("%s = %v, want %v", k, page[k], v)
		}
	}
	// The address depends on the storage settings; the key must be in it.
	if u, _ := page["cover_url"].(string); !strings.HasSuffix(u, "/covers/test.png") {
		t.Errorf("cover_url = %v, want an address", page["cover_url"])
	}

	// The syllabus has the modules and lesson titles in their order, without the contents.
	var syllabus []string
	for _, m := range page["modules"].([]any) {
		m := m.(map[string]any)
		syllabus = append(syllabus, "module "+m["title"].(string))
		for _, l := range m["lessons"].([]any) {
			l := l.(map[string]any)
			if _, ok := l["text_content"]; ok {
				t.Errorf("lesson %v has its content on the course page", l)
			}
			syllabus = append(syllabus, l["type"].(string)+" "+l["title"].(string))
		}
	}
	wantSyllabus := []string{"module Basics", "text Hello", "module Basics", "video Packages"}
	if !reflect.DeepEqual(syllabus, wantSyllabus) {
		t.Errorf("syllabus %v, want %v", syllabus, wantSyllabus)
	}
}

// A guest cannot tell a course that is not public from a missing one.
func TestFRCAT05_OnlyPublicCoursesHaveAPage(t *testing.T) {
	a := newAPI(t)
	bearer := authtest.Bearer(t, a.jwt, a.addUser(t, user.RoleAuthor), user.RoleAuthor)
	draft := newCourse(t, a, bearer)
	pending := newCourse(t, a, bearer)
	pending.fill(t)
	expect(t, "submit", pending.submit(), http.StatusOK)
	hidden := newCourse(t, a, bearer)
	hidden.fill(t)
	hidden.publish(t)
	if _, err := a.pool.Exec(context.Background(), `UPDATE courses SET hidden_at = now() WHERE id = $1`, hidden.id); err != nil {
		t.Fatalf("hide course: %v", err)
	}

	for name, id := range map[string]string{
		"draft": draft.id, "pending review": pending.id, "hidden": hidden.id, "unknown": anyID, "malformed ID": "123",
	} {
		t.Run(name, func(t *testing.T) {
			rec := a.get("/courses/"+id, "")
			if rec.Code != http.StatusNotFound || errorCode(t, rec) != "not_found" {
				t.Errorf("status %d (%s), want 404 not_found", rec.Code, rec.Body)
			}
		})
	}
}

// The access token is optional, but a token that is sent must be valid.
func TestFRCAT05_PageReadsAnOptionalToken(t *testing.T) {
	a := newAPI(t)
	c := newCourse(t, a, authtest.Bearer(t, a.jwt, a.addUser(t, user.RoleAuthor), user.RoleAuthor))
	c.fill(t)
	c.publish(t)

	student := authtest.Bearer(t, a.jwt, a.addUser(t, user.RoleStudent), user.RoleStudent)
	if rec := a.get("/courses/"+c.id, student); rec.Code != http.StatusOK {
		t.Errorf("student: status %d (%s), want 200", rec.Code, rec.Body)
	}
	rec := a.get("/courses/"+c.id, "Bearer abc")
	if rec.Code != http.StatusUnauthorized || errorCode(t, rec) != "unauthorized" {
		t.Errorf("broken token: status %d (%s), want 401 unauthorized", rec.Code, rec.Body)
	}
}
