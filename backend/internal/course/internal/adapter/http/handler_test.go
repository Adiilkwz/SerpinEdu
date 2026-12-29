package http

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/course/internal/domain"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/course/internal/usecase"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/httpserver"
)

const courseID = "1f2e3d4c-5b6a-4978-8a9b-0c1d2e3f4a5b"

// fakeUseCases records the course change and returns err from every call.
type fakeUseCases struct {
	err    error
	change *domain.CourseChange
}

func (f *fakeUseCases) CreateCourse(context.Context, string, usecase.CourseInput) (usecase.AuthorCourse, error) {
	return usecase.AuthorCourse{}, f.err
}
func (f *fakeUseCases) GetCourse(context.Context, string, string) (usecase.AuthorCourse, error) {
	return usecase.AuthorCourse{}, f.err
}
func (f *fakeUseCases) UpdateCourse(_ context.Context, _, _ string, c domain.CourseChange) (usecase.AuthorCourse, error) {
	f.change = &c
	return usecase.AuthorCourse{}, f.err
}
func (f *fakeUseCases) AddModule(context.Context, string, string, string) (domain.Module, error) {
	return domain.Module{}, f.err
}
func (f *fakeUseCases) RenameModule(context.Context, string, string, string) (domain.Module, error) {
	return domain.Module{}, f.err
}
func (f *fakeUseCases) DeleteModule(context.Context, string, string) error { return f.err }
func (f *fakeUseCases) AddLesson(context.Context, string, string, usecase.LessonInput) (domain.Lesson, error) {
	return domain.Lesson{}, f.err
}
func (f *fakeUseCases) UpdateLesson(context.Context, string, string, domain.LessonChange) (domain.Lesson, error) {
	return domain.Lesson{}, f.err
}
func (f *fakeUseCases) DeleteLesson(context.Context, string, string) error { return f.err }
func (f *fakeUseCases) ReorderStructure(context.Context, string, string, domain.Structure) (usecase.AuthorCourse, error) {
	return usecase.AuthorCourse{}, f.err
}

func (f *fakeUseCases) Submit(context.Context, string, string) (string, error) {
	return "pending_review", f.err
}

func serve(uc UseCases, loggedIn bool, method, path, body string) (int, map[string]any) {
	currentUser := func(*http.Request) (string, bool) { return "author-1", loggedIn }
	h := NewHandler(uc, nil, currentUser, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	router := httpserver.NewRouter(nil)
	router.HandleFunc(http.MethodPost, "/author/courses", httpserver.Public(), h.CreateCourse)
	router.HandleFunc(http.MethodGet, "/author/courses/{course_id}", httpserver.Public(), h.GetCourse)
	router.HandleFunc(http.MethodPatch, "/author/courses/{course_id}", httpserver.Public(), h.UpdateCourse)
	router.HandleFunc(http.MethodPost, "/author/courses/{course_id}/submit", httpserver.Public(), h.SubmitCourse)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(method, "/api/v1"+path, bytes.NewBufferString(body)))
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func TestNFRSEC03_AuthorEndpointsNeedLogin(t *testing.T) {
	code, body := serve(&fakeUseCases{}, false, http.MethodPost, "/author/courses", `{"title":"T","category":"data"}`)
	if code != http.StatusUnauthorized || body["error"].(map[string]any)["code"] != "unauthorized" {
		t.Errorf("status %d, body %v; want 401 unauthorized", code, body)
	}
}

func TestErrorsOfUseCasesMapToTheContract(t *testing.T) {
	cases := []struct {
		err    error
		status int
		code   string
	}{
		{domain.ErrNotFound, 404, "not_found"},
		{domain.ErrForbidden, 403, "forbidden"},
		{domain.ErrNotEditable, 409, "course_not_editable"},
		{&domain.ValidationError{Fields: []domain.FieldError{{Field: "title", Code: "required"}}}, 400, "validation_error"},
	}
	for _, c := range cases {
		code, body := serve(&fakeUseCases{err: c.err}, true, http.MethodGet, "/author/courses/"+courseID, "")
		if code != c.status || body["error"].(map[string]any)["code"] != c.code {
			t.Errorf("%v: status %d, body %v; want %d %s", c.err, code, body, c.status, c.code)
		}
	}
}

func TestMalformedPathIDIsNotFound(t *testing.T) {
	if code, _ := serve(&fakeUseCases{}, true, http.MethodGet, "/author/courses/123", ""); code != http.StatusNotFound {
		t.Errorf("status %d, want 404", code)
	}
}

func TestInvalidJSONIsAValidationError(t *testing.T) {
	code, body := serve(&fakeUseCases{}, true, http.MethodPost, "/author/courses", `{"title":`)
	if code != http.StatusBadRequest || body["error"].(map[string]any)["code"] != "validation_error" {
		t.Errorf("status %d, body %v", code, body)
	}
	code, body = serve(&fakeUseCases{}, true, http.MethodPost, "/author/courses", `{"title":5}`)
	want := []any{map[string]any{"field": "title", "code": "invalid_format"}}
	if code != http.StatusBadRequest || !reflect.DeepEqual(body["error"].(map[string]any)["details"], want) {
		t.Errorf("status %d, body %v", code, body)
	}
}

func TestFRAUT02_PatchTellsNullFromAbsent(t *testing.T) {
	uc := &fakeUseCases{}
	serve(uc, true, http.MethodPatch, "/author/courses/"+courseID, `{"description":null,"level":"advanced"}`)
	c := uc.change
	if c == nil || !c.Description.Set || c.Description.Value != nil || !c.Level.Set || *c.Level.Value != "advanced" || c.Title.Set {
		t.Errorf("change %+v", c)
	}
}

func TestFRAUT07_SubmitAnswersTheNewStatus(t *testing.T) {
	code, body := serve(&fakeUseCases{}, true, http.MethodPost, "/author/courses/"+courseID+"/submit", "")
	if code != http.StatusOK || body["course_id"] != courseID || body["status"] != "pending_review" {
		t.Errorf("status %d, body %v; want 200 with course_id and pending_review", code, body)
	}
}

func TestFRAUT07_NotReadyCourseListsTheMissingItems(t *testing.T) {
	err := &domain.NotReadyError{Fields: []domain.FieldError{
		{Field: "cover", Code: "required"}, {Field: "modules[1].lessons", Code: "required"},
	}}
	code, body := serve(&fakeUseCases{err: err}, true, http.MethodPost, "/author/courses/"+courseID+"/submit", "")
	if code != http.StatusConflict {
		t.Fatalf("status %d, want 409", code)
	}
	e := body["error"].(map[string]any)
	want := []any{
		map[string]any{"field": "cover", "code": "required"},
		map[string]any{"field": "modules[1].lessons", "code": "required"},
	}
	if e["code"] != "course_not_ready" || !reflect.DeepEqual(e["details"], want) {
		t.Errorf("error %v; want course_not_ready with %v", e, want)
	}
}
