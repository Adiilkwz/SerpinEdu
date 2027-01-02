package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync"
	"testing"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/auth/authtest"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/user"
)

// learningCourse is a published course with three lessons in two modules: a text lesson
// in module 1, then a video lesson and a test lesson in module 2.
type learningCourse struct {
	courseFixture
	text, video, test string
}

func newLearningCourse(t *testing.T, a *api) learningCourse {
	t.Helper()
	c := newCourse(t, a, authtest.Bearer(t, a.jwt, a.addUser(t, user.RoleAuthor), user.RoleAuthor))
	c.fill(t)
	second := c.addModule(t)
	video := readIDOf(expect(t, "add video", a.send(http.MethodPost, "/author/modules/"+second+"/lessons",
		`{"title":"Packages","type":"video","video_url":"https://youtu.be/abc"}`, c.bearer), http.StatusCreated))
	test := readIDOf(expect(t, "add test", a.send(http.MethodPost, "/author/modules/"+second+"/lessons",
		`{"title":"Quiz","type":"test"}`, c.bearer), http.StatusCreated))
	course := expect(t, "author course", a.send(http.MethodGet, "/author/courses/"+c.id, "", c.bearer), http.StatusOK)
	first := course["modules"].([]any)[0].(map[string]any)["lessons"].([]any)[0].(map[string]any)["id"].(string)
	c.publish(t)
	return learningCourse{courseFixture: c, text: first, video: video, test: test}
}

// readIDOf reads "id" from a decoded JSON object.
func readIDOf(m map[string]any) string { s, _ := m["id"].(string); return s }

func (a *api) lesson(id, bearer string) *httptest.ResponseRecorder {
	return a.send(http.MethodGet, "/lessons/"+id, "", bearer)
}

func (a *api) complete(id, bearer string) *httptest.ResponseRecorder {
	return a.send(http.MethodPost, "/lessons/"+id+"/complete", "", bearer)
}

func ref(m map[string]any, field string) string {
	if r, ok := m[field].(map[string]any); ok {
		return r["id"].(string) + " " + r["title"].(string)
	}
	return "null"
}

func TestFRLRN03_EnrolledStudentOpensLessonsInOrder(t *testing.T) {
	a := newAPI(t)
	c := newLearningCourse(t, a)
	_, student := a.student(t, true)
	expect(t, "enrol", a.enroll(c.id, student), http.StatusCreated)

	first := expect(t, "text lesson", a.lesson(c.text, student), http.StatusOK)
	want := map[string]any{
		"id": c.text, "course_id": c.id, "title": "Hello", "type": "text", "video_url": nil,
		"text_content": "Hello, world.", "completed": false, "previous_lesson": nil,
	}
	for k, v := range want {
		if !reflect.DeepEqual(first[k], v) {
			t.Errorf("%s = %v, want %v", k, first[k], v)
		}
	}
	if len(first) != 10 || first["module_id"] == nil {
		t.Errorf("%d fields, want the 10 of Lesson: %v", len(first), first)
	}
	// The next lesson of the last lesson of module 1 is the first lesson of module 2.
	if got := ref(first, "next_lesson"); got != c.video+" Packages" {
		t.Errorf("next_lesson %s, want the video lesson", got)
	}

	video := expect(t, "video lesson", a.lesson(c.video, student), http.StatusOK)
	if ref(video, "previous_lesson") != c.text+" Hello" || ref(video, "next_lesson") != c.test+" Quiz" ||
		video["video_url"] != "https://youtu.be/abc" || video["text_content"] != nil {
		t.Errorf("video lesson %v", video)
	}
	last := expect(t, "test lesson", a.lesson(c.test, student), http.StatusOK)
	if last["next_lesson"] != nil || ref(last, "previous_lesson") != c.video+" Packages" {
		t.Errorf("test lesson %v", last)
	}

	expect(t, "complete", a.complete(c.text, student), http.StatusOK)
	if got := expect(t, "text lesson", a.lesson(c.text, student), http.StatusOK); got["completed"] != true {
		t.Errorf("completed = %v after the completion, want true", got["completed"])
	}
}

func TestFRLRN03_WhoMayOpenALesson(t *testing.T) {
	a := newAPI(t)
	c := newLearningCourse(t, a)
	_, student := a.student(t, true)
	admin := authtest.Bearer(t, a.jwt, a.addUser(t, user.RoleAdministrator), user.RoleAdministrator)
	otherAuthor := authtest.Bearer(t, a.jwt, a.addSecondAuthor(t), user.RoleAuthor)

	tests := map[string]struct {
		lessonID, bearer string
		status           int
		code             string
	}{
		"student who is not enrolled": {c.text, student, http.StatusForbidden, "not_enrolled"},
		"another author":              {c.text, otherAuthor, http.StatusForbidden, "not_enrolled"},
		"author of the course":        {c.text, c.bearer, http.StatusOK, ""},
		"administrator":               {c.text, admin, http.StatusOK, ""},
		"no token":                    {c.text, "", http.StatusUnauthorized, "unauthorized"},
		"unknown lesson":              {anyID, student, http.StatusNotFound, "not_found"},
		"malformed ID":                {"123", student, http.StatusNotFound, "not_found"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			rec := a.lesson(tc.lessonID, tc.bearer)
			if rec.Code != tc.status || (tc.code != "" && errorCode(t, rec) != tc.code) {
				t.Errorf("status %d (%s), want %d %s", rec.Code, rec.Body, tc.status, tc.code)
			}
		})
	}
}

func (a *api) completions(t *testing.T, lessonID string) int {
	t.Helper()
	var n int
	if err := a.pool.QueryRow(context.Background(),
		`SELECT count(*) FROM lesson_completions WHERE lesson_id = $1`, lessonID).Scan(&n); err != nil {
		t.Fatalf("count completions: %v", err)
	}
	return n
}

func TestFRLRN05_CompletingTwiceKeepsOneRow(t *testing.T) {
	a := newAPI(t)
	c := newLearningCourse(t, a)
	_, student := a.student(t, true)
	expect(t, "enrol", a.enroll(c.id, student), http.StatusCreated)

	first := expect(t, "complete", a.complete(c.text, student), http.StatusOK)
	progress := map[string]any{"completed": 1.0, "total": 3.0, "percent": 33.0}
	if first["lesson_id"] != c.text || !reflect.DeepEqual(first["course_progress"], progress) || first["completed_at"] == nil {
		t.Errorf("completion %v", first)
	}
	// Until DIP-39 nothing is awarded.
	gamification := map[string]any{
		"xp_awarded": 0.0, "xp_total": 0.0, "level": 1.0, "next_level_xp": 0.0,
		"streak": map[string]any{"current": 0.0, "today_counted": false}, "achievements_unlocked": []any{},
	}
	if !reflect.DeepEqual(first["gamification"], gamification) {
		t.Errorf("gamification %v, want %v", first["gamification"], gamification)
	}

	again := expect(t, "complete again", a.complete(c.text, student), http.StatusOK)
	if again["completed_at"] != first["completed_at"] || !reflect.DeepEqual(again["course_progress"], progress) {
		t.Errorf("second completion %v, want the first time and the same progress", again)
	}
	if n := a.completions(t, c.text); n != 1 {
		t.Errorf("%d rows, want 1", n)
	}

	second := expect(t, "complete video", a.complete(c.video, student), http.StatusOK)
	if want := map[string]any{"completed": 2.0, "total": 3.0, "percent": 66.0}; !reflect.DeepEqual(second["course_progress"], want) {
		t.Errorf("progress %v, want %v", second["course_progress"], want)
	}
}

func TestFRLRN05_ParallelCompletionsGiveOneRow(t *testing.T) {
	a := newAPI(t)
	c := newLearningCourse(t, a)
	_, student := a.student(t, true)
	expect(t, "enrol", a.enroll(c.id, student), http.StatusCreated)

	var wg sync.WaitGroup
	codes := make([]int, 10)
	for i := range codes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes[i] = a.complete(c.text, student).Code
		}()
	}
	wg.Wait()
	for _, code := range codes {
		if code != http.StatusOK {
			t.Errorf("status %d, want 200 (%v)", code, codes)
		}
	}
	if n := a.completions(t, c.text); n != 1 {
		t.Errorf("%d rows, want 1", n)
	}
}

func TestFRLRN05_WhoMayCompleteALesson(t *testing.T) {
	a := newAPI(t)
	c := newLearningCourse(t, a)
	_, student := a.student(t, true)
	expect(t, "enrol", a.enroll(c.id, student), http.StatusCreated)
	otherAuthorID := a.addSecondAuthor(t)
	admin := authtest.Bearer(t, a.jwt, a.addUser(t, user.RoleAdministrator), user.RoleAdministrator)

	tests := map[string]struct {
		lessonID, bearer string
		status           int
		code             string
	}{
		"test lesson":                {c.test, student, http.StatusConflict, "lesson_not_completable"},
		"author who is not enrolled": {c.text, authtest.Bearer(t, a.jwt, otherAuthorID, user.RoleAuthor), http.StatusForbidden, "not_enrolled"},
		"author of the course":       {c.text, c.bearer, http.StatusForbidden, "not_enrolled"},
		"administrator":              {c.text, admin, http.StatusForbidden, "forbidden"},
		"unknown lesson":             {anyID, student, http.StatusNotFound, "not_found"},
		"no token":                   {c.text, "", http.StatusUnauthorized, "unauthorized"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			rec := a.complete(tc.lessonID, tc.bearer)
			if rec.Code != tc.status || errorCode(t, rec) != tc.code {
				t.Errorf("status %d (%s), want %d %s", rec.Code, rec.Body, tc.status, tc.code)
			}
		})
	}
	if n := a.completions(t, c.text) + a.completions(t, c.test); n != 0 {
		t.Errorf("%d rows, want 0", n)
	}
}
