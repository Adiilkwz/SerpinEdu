package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/auth/authtest"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/user"
)

func (a *api) confirmEmail(t *testing.T, userID string) {
	t.Helper()
	if _, err := a.pool.Exec(context.Background(),
		`UPDATE users SET email_confirmed_at = now() WHERE id = $1`, userID); err != nil {
		t.Fatalf("confirm email: %v", err)
	}
}

// student adds a student; confirmed sets the email as confirmed.
func (a *api) student(t *testing.T, confirmed bool) (id, bearer string) {
	t.Helper()
	id = a.addUser(t, user.RoleStudent)
	if confirmed {
		a.confirmEmail(t, id)
	}
	return id, authtest.Bearer(t, a.jwt, id, user.RoleStudent)
}

// publishedCourse creates a published free course of a new author.
func publishedCourse(t *testing.T, a *api) courseFixture {
	t.Helper()
	c := newCourse(t, a, authtest.Bearer(t, a.jwt, a.addUser(t, user.RoleAuthor), user.RoleAuthor))
	c.fill(t)
	c.publish(t)
	return c
}

func (a *api) enroll(courseID, bearer string) *httptest.ResponseRecorder {
	return a.send(http.MethodPost, "/courses/"+courseID+"/enrollment", "", bearer)
}

func (a *api) studentsCount(t *testing.T, courseID string) float64 {
	t.Helper()
	return expect(t, "course page", a.get("/courses/"+courseID, ""), http.StatusOK)["students_count"].(float64)
}

func TestFRLRN01_StudentEnrolsInAFreeCourse(t *testing.T) {
	a := newAPI(t)
	c := publishedCourse(t, a)
	_, student := a.student(t, true)

	got := expect(t, "enrol", a.enroll(c.id, student), http.StatusCreated)
	if got["course_id"] != c.id || got["progress_percent"] != 0.0 || got["enrolled_at"] == nil || len(got) != 3 {
		t.Errorf("enrolment %v", got)
	}
	if n := a.studentsCount(t, c.id); n != 1 {
		t.Errorf("students_count %v, want 1", n)
	}

	rec := a.enroll(c.id, student)
	if rec.Code != http.StatusConflict || errorCode(t, rec) != "already_enrolled" {
		t.Errorf("second enrolment: status %d (%s), want 409 already_enrolled", rec.Code, rec.Body)
	}

	// An author may also learn in courses.
	authorID := a.addSecondAuthor(t)
	a.confirmEmail(t, authorID)
	expect(t, "author enrols", a.enroll(c.id, authtest.Bearer(t, a.jwt, authorID, user.RoleAuthor)), http.StatusCreated)
	if n := a.studentsCount(t, c.id); n != 2 {
		t.Errorf("students_count %v, want 2", n)
	}
}

// Parallel requests of one student give one enrolment: the unique key decides.
func TestFRLRN01_ParallelEnrolmentsGiveOneRow(t *testing.T) {
	a := newAPI(t)
	c := publishedCourse(t, a)
	_, student := a.student(t, true)

	const n = 10
	codes := make([]int, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes[i] = a.enroll(c.id, student).Code
		}()
	}
	wg.Wait()
	created := 0
	for _, code := range codes {
		switch code {
		case http.StatusCreated:
			created++
		case http.StatusConflict:
		default:
			t.Errorf("status %d, want 201 or 409", code)
		}
	}
	if created != 1 {
		t.Errorf("%d enrolments created, want 1 (%v)", created, codes)
	}
}

func TestFRACC02_UnconfirmedEmailCannotEnrol(t *testing.T) {
	a := newAPI(t)
	c := publishedCourse(t, a)
	_, student := a.student(t, false)

	rec := a.enroll(c.id, student)
	if rec.Code != http.StatusForbidden || errorCode(t, rec) != "email_not_confirmed" {
		t.Fatalf("status %d (%s), want 403 email_not_confirmed", rec.Code, rec.Body)
	}
	if n := a.studentsCount(t, c.id); n != 0 {
		t.Errorf("students_count %v, want 0", n)
	}
}

func TestFRLRN01_PaidCourseNeedsPayment(t *testing.T) {
	a := newAPI(t)
	c := newCourse(t, a, authtest.Bearer(t, a.jwt, a.addUser(t, user.RoleAuthor), user.RoleAuthor))
	c.fill(t)
	expect(t, "set price", a.send(http.MethodPatch, "/author/courses/"+c.id,
		`{"price":{"amount":1999,"currency":"USD"}}`, c.bearer), http.StatusOK)
	c.publish(t)
	_, student := a.student(t, true)

	rec := a.enroll(c.id, student)
	if rec.Code != http.StatusConflict || errorCode(t, rec) != "payment_required" {
		t.Errorf("status %d (%s), want 409 payment_required", rec.Code, rec.Body)
	}
}

func TestFRLRN01_OnlyPublicCoursesCanBeJoined(t *testing.T) {
	a := newAPI(t)
	draft := newCourse(t, a, authtest.Bearer(t, a.jwt, a.addUser(t, user.RoleAuthor), user.RoleAuthor))
	_, student := a.student(t, true)

	for name, id := range map[string]string{"draft": draft.id, "unknown": anyID, "malformed ID": "123"} {
		t.Run(name, func(t *testing.T) {
			rec := a.enroll(id, student)
			if rec.Code != http.StatusNotFound || errorCode(t, rec) != "not_found" {
				t.Errorf("status %d (%s), want 404 not_found", rec.Code, rec.Body)
			}
		})
	}
}

func TestNFRSEC03_EnrolmentNeedsAStudentOrAnAuthor(t *testing.T) {
	a := newAPI(t)
	if rec := a.enroll(anyID, ""); rec.Code != http.StatusUnauthorized || errorCode(t, rec) != "unauthorized" {
		t.Errorf("no token: status %d (%s), want 401", rec.Code, rec.Body)
	}
	admin := authtest.Bearer(t, a.jwt, a.addUser(t, user.RoleAdministrator), user.RoleAdministrator)
	if rec := a.enroll(anyID, admin); rec.Code != http.StatusForbidden || errorCode(t, rec) != "forbidden" {
		t.Errorf("administrator: status %d (%s), want 403 forbidden", rec.Code, rec.Body)
	}
}
