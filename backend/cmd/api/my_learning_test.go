package main

import (
	"context"
	"net/http"
	"reflect"
	"testing"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/auth/authtest"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/user"
)

// otherStudent adds a second student with a confirmed email; addUser gives every student
// the same email.
func (a *api) otherStudent(t *testing.T) string {
	t.Helper()
	var id string
	err := a.pool.QueryRow(context.Background(), `
		INSERT INTO users (name, email, password_hash, role, interface_language, time_zone, email_confirmed_at)
		VALUES ('Other Student', 'student-' || gen_random_uuid() || '@example.com', 'not-a-real-hash',
		        'student', 'en', 'Asia/Almaty', now())
		RETURNING id`).Scan(&id)
	if err != nil {
		t.Fatalf("add student: %v", err)
	}
	return authtest.Bearer(t, a.jwt, id, user.RoleStudent)
}

func (a *api) myLearning(t *testing.T, query, bearer string) map[string]any {
	t.Helper()
	return expect(t, "my learning", a.get("/me/enrollments"+query, bearer), http.StatusOK)
}

// catalogItem returns the course as GET /courses lists it.
func (a *api) catalogItem(t *testing.T, courseID string) map[string]any {
	t.Helper()
	for _, it := range expect(t, "catalog", a.get("/courses?page_size=100", ""), http.StatusOK)["items"].([]any) {
		if it := it.(map[string]any); it["id"] == courseID {
			return it
		}
	}
	t.Fatalf("course %s is not in the catalog", courseID)
	return nil
}

func courseIDs(page map[string]any) []string {
	ids := []string{}
	for _, it := range page["items"].([]any) {
		ids = append(ids, it.(map[string]any)["course"].(map[string]any)["id"].(string))
	}
	return ids
}

func TestFRLRN12_MyLearningListsCoursesWithProgress(t *testing.T) {
	a := newAPI(t)
	first := newLearningCourse(t, a) // three lessons
	second := newCourse(t, a, first.bearer)
	second.fill(t) // one lesson
	second.publish(t)
	studentID, student := a.student(t, true)

	expect(t, "enrol in first", a.enroll(first.id, student), http.StatusCreated)
	expect(t, "enrol in second", a.enroll(second.id, student), http.StatusCreated)
	// The first enrolment is made a day older, so the order does not depend on the clock.
	a.exec(t, `UPDATE enrollments SET created_at = created_at - interval '1 day'
		WHERE student_id = '`+studentID+`' AND course_id = '`+first.id+`'`)
	expect(t, "complete", a.complete(first.text, student), http.StatusOK)

	page := a.myLearning(t, "", student)
	if got := courseIDs(page); !reflect.DeepEqual(got, []string{second.id, first.id}) {
		t.Fatalf("courses %v, want the newest enrolment first", got)
	}
	if page["page"] != 1.0 || page["page_size"] != 20.0 || page["total"] != 2.0 {
		t.Errorf("paging %v %v %v, want 1 20 2", page["page"], page["page_size"], page["total"])
	}
	items := page["items"].([]any)
	want := []map[string]any{
		{"completed": 0.0, "total": 1.0, "percent": 0.0},
		{"completed": 1.0, "total": 3.0, "percent": 33.0},
	}
	for i, it := range items {
		it := it.(map[string]any)
		if !reflect.DeepEqual(it["progress"], any(want[i])) {
			t.Errorf("item %d: progress %v, want %v", i, it["progress"], want[i])
		}
		if it["enrolled_at"] == nil || len(it) != 3 {
			t.Errorf("item %d: %v, want course, enrolled_at and progress", i, it)
		}
		// The course has the same fields as in the catalog.
		course := it["course"].(map[string]any)
		if catalog := a.catalogItem(t, course["id"].(string)); !reflect.DeepEqual(course, catalog) {
			t.Errorf("item %d: course %v, want the catalog item %v", i, course, catalog)
		}
	}

	second2 := a.myLearning(t, "?page=2&page_size=1", student)
	if got := courseIDs(second2); !reflect.DeepEqual(got, []string{first.id}) || second2["total"] != 2.0 {
		t.Errorf("page 2 of size 1: %v, total %v; want the first course, total 2", got, second2["total"])
	}
	if got := courseIDs(a.myLearning(t, "?page=3&page_size=1", student)); len(got) != 0 {
		t.Errorf("page after the last one: %v, want none", got)
	}

	// Another student sees only their own courses.
	empty := a.myLearning(t, "", a.otherStudent(t))
	if len(courseIDs(empty)) != 0 || empty["total"] != 0.0 {
		t.Errorf("a student without enrolments gets %v", empty)
	}
}

func TestFRLRN12_MyLearningOfAnAuthor(t *testing.T) {
	a := newAPI(t)
	c := publishedCourse(t, a)
	other := a.addSecondAuthor(t)
	a.confirmEmail(t, other)
	author := authtest.Bearer(t, a.jwt, other, user.RoleAuthor)
	expect(t, "enrol", a.enroll(c.id, author), http.StatusCreated)
	if got := courseIDs(a.myLearning(t, "", author)); !reflect.DeepEqual(got, []string{c.id}) {
		t.Errorf("courses %v, want the course", got)
	}
}

func TestFRLRN12_MyLearningRejectsABadPage(t *testing.T) {
	a := newAPI(t)
	_, student := a.student(t, true)
	for query, field := range map[string]string{
		"?page=0": "page", "?page_size=0": "page_size", "?page_size=101": "page_size",
		"?page=x": "page", "?page_size=1.5": "page_size",
	} {
		rec := a.get("/me/enrollments"+query, student)
		wantError(t, rec, http.StatusBadRequest, "validation_error")
		errBody, _ := decodeJSON(t, rec)["error"].(map[string]any)
		details, _ := errBody["details"].([]any)
		if len(details) != 1 || details[0].(map[string]any)["field"] != field {
			t.Errorf("%s: details %v, want the field %s", query, details, field)
		}
	}
}

func TestFRLRN07_CoursePageShowsTheProgressOfAnEnrolledUser(t *testing.T) {
	a := newAPI(t)
	c := newLearningCourse(t, a)
	_, student := a.student(t, true)
	other := a.otherStudent(t)

	if page := expect(t, "before enrolment", a.get("/courses/"+c.id, student), http.StatusOK); page["enrollment"] != nil {
		t.Errorf("enrollment %v before enrolment, want null", page["enrollment"])
	}
	expect(t, "enrol", a.enroll(c.id, student), http.StatusCreated)
	expect(t, "complete video", a.complete(c.video, student), http.StatusOK)
	expect(t, "complete text", a.complete(c.text, student), http.StatusOK)

	page := expect(t, "enrolled", a.get("/courses/"+c.id, student), http.StatusOK)
	e, _ := page["enrollment"].(map[string]any)
	if e == nil || e["enrolled_at"] == nil || len(e) != 3 {
		t.Fatalf("enrollment %v, want enrolled_at, progress and completed_lesson_ids", page["enrollment"])
	}
	if want := map[string]any{"completed": 2.0, "total": 3.0, "percent": 66.0}; !reflect.DeepEqual(e["progress"], any(want)) {
		t.Errorf("progress %v, want %v", e["progress"], want)
	}
	// The completed lessons are listed in the order of the course, not of completion.
	if got, want := e["completed_lesson_ids"], []any{c.text, c.video}; !reflect.DeepEqual(got, want) {
		t.Errorf("completed_lesson_ids %v, want %v", got, want)
	}

	// A guest and a user who is not enrolled get no enrolment.
	for name, bearer := range map[string]string{"guest": "", "other student": other} {
		if page := expect(t, name, a.get("/courses/"+c.id, bearer), http.StatusOK); page["enrollment"] != nil {
			t.Errorf("%s: enrollment %v, want null", name, page["enrollment"])
		}
	}
}
