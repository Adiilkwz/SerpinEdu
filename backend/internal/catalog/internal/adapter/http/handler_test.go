package http

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/catalog/internal/domain"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/httpserver"
)

// fakeUseCases records the search it was called with and returns the prepared result.
type fakeUseCases struct {
	categories []domain.Category
	page       domain.CoursePage
	err        error
	gotSearch  *domain.Search
}

func (f *fakeUseCases) ListCategories(context.Context) ([]domain.Category, error) {
	return f.categories, f.err
}

func (f *fakeUseCases) ListCourses(_ context.Context, s domain.Search) (domain.CoursePage, error) {
	f.gotSearch = &s
	return f.page, f.err
}

func newRouter(uc UseCases, coverURL CoverURLFunc) *httpserver.Router {
	h := NewHandler(uc, coverURL, slog.New(slog.NewTextHandler(io.Discard, nil)))
	router := httpserver.NewRouter(nil)
	router.HandleFunc(http.MethodGet, "/categories", httpserver.Public(), h.ListCategories)
	router.HandleFunc(http.MethodGet, "/courses", httpserver.Public(), h.ListCourses)
	return router
}

func get(t *testing.T, router http.Handler, target string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode %q: %v", rec.Body.String(), err)
	}
	return rec, body
}

func TestListCategoriesReturnsSlugsAndNames(t *testing.T) {
	uc := &fakeUseCases{categories: []domain.Category{{Slug: "data", NameEN: "Data", NameRU: "Данные"}}}
	rec, body := get(t, newRouter(uc, nil), "/api/v1/categories")

	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, want 200", rec.Code)
	}
	want := map[string]any{"items": []any{
		map[string]any{"slug": "data", "name": map[string]any{"en": "Data", "ru": "Данные"}},
	}}
	if !reflect.DeepEqual(body, want) {
		t.Errorf("body %v, want %v", body, want)
	}
}

func TestListCategoriesEmptyIsAnEmptyList(t *testing.T) {
	_, body := get(t, newRouter(&fakeUseCases{}, nil), "/api/v1/categories")
	if items, ok := body["items"].([]any); !ok || len(items) != 0 {
		t.Errorf("items %v, want []", body["items"])
	}
}

func TestFRCAT01_ListCoursesResponseMatchesContract(t *testing.T) {
	uc := &fakeUseCases{page: domain.CoursePage{
		Items: []domain.CourseSummary{{
			ID: "c1", Title: "Python Fundamentals", AuthorID: "a1", AuthorName: "Aliya Sarsen",
			CategorySlug: "programming", Level: "beginner", Language: "en",
			Price:          domain.Price{AmountCents: 0, Currency: "USD"},
			CoverObjectKey: "covers/k.png", StudentsCount: 3, PublishedAt: time.Now(),
		}},
		Page: 1, PageSize: 20, Total: 1,
	}}
	coverURL := func(key string) string { return "http://localhost:9000/serpinedu-media/" + key }
	rec, body := get(t, newRouter(uc, coverURL), "/api/v1/courses")

	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, want 200", rec.Code)
	}
	want := map[string]any{
		"items": []any{map[string]any{
			"id": "c1", "title": "Python Fundamentals",
			"author":   map[string]any{"id": "a1", "name": "Aliya Sarsen"},
			"category": "programming", "level": "beginner", "language": "en",
			"price":          map[string]any{"amount": 0.0, "currency": "USD"},
			"rating":         map[string]any{"average": nil, "count": 0.0},
			"students_count": 3.0,
			"cover_url":      "http://localhost:9000/serpinedu-media/covers/k.png",
		}},
		"page": 1.0, "page_size": 20.0, "total": 1.0,
	}
	if !reflect.DeepEqual(body, want) {
		t.Errorf("body\n%v\nwant\n%v", body, want)
	}
	if *uc.gotSearch != (domain.Search{Query: "", Page: 1, PageSize: 20}) {
		t.Errorf("search %+v, want the defaults", *uc.gotSearch)
	}
}

func TestFRCAT01_CourseWithoutCoverHasNullCoverURL(t *testing.T) {
	uc := &fakeUseCases{page: domain.CoursePage{Items: []domain.CourseSummary{{ID: "c1"}}, Page: 1, PageSize: 20, Total: 1}}
	_, body := get(t, newRouter(uc, nil), "/api/v1/courses")
	item := body["items"].([]any)[0].(map[string]any)
	if v, ok := item["cover_url"]; !ok || v != nil {
		t.Errorf("cover_url %v (present %v), want null", v, ok)
	}
}

func TestFRCAT02_ListCoursesPassesTheSearch(t *testing.T) {
	uc := &fakeUseCases{}
	rec, body := get(t, newRouter(uc, nil), "/api/v1/courses?q=+python+&page=2&page_size=5")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, want 200", rec.Code)
	}
	if *uc.gotSearch != (domain.Search{Query: "python", Page: 2, PageSize: 5}) {
		t.Errorf("search %+v", *uc.gotSearch)
	}
	// A search with no matches returns an empty list, not null (FR-CAT-02 criterion 2).
	if items, ok := body["items"].([]any); !ok || len(items) != 0 {
		t.Errorf("items %v, want []", body["items"])
	}
}

func TestListCoursesRejectsInvalidParameters(t *testing.T) {
	long := ""
	for range domain.MaxQueryLength + 1 {
		long += "a"
	}
	cases := []struct {
		query string
		want  []any
	}{
		{"q=" + long, []any{map[string]any{"field": "q", "code": "too_long"}}},
		{"page=0", []any{map[string]any{"field": "page", "code": "out_of_range"}}},
		{"page_size=101", []any{map[string]any{"field": "page_size", "code": "out_of_range"}}},
		{"page=abc&page_size=1.5", []any{
			map[string]any{"field": "page", "code": "invalid_format"},
			map[string]any{"field": "page_size", "code": "invalid_format"},
		}},
	}
	for _, c := range cases {
		t.Run(c.query[:min(len(c.query), 20)], func(t *testing.T) {
			uc := &fakeUseCases{}
			rec, body := get(t, newRouter(uc, nil), "/api/v1/courses?"+c.query)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status %d, want 400", rec.Code)
			}
			e := body["error"].(map[string]any)
			if e["code"] != "validation_error" || !reflect.DeepEqual(e["details"], c.want) {
				t.Errorf("error %v, want validation_error with %v", e, c.want)
			}
			if uc.gotSearch != nil {
				t.Error("the use case was called for an invalid request")
			}
		})
	}
}

func TestListCoursesHidesInternalErrors(t *testing.T) {
	uc := &fakeUseCases{err: errors.New("connection refused")}
	rec, body := get(t, newRouter(uc, nil), "/api/v1/courses")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status %d, want 500", rec.Code)
	}
	if e := body["error"].(map[string]any); e["code"] != "internal_error" || e["message"] == "connection refused" {
		t.Errorf("error %v", e)
	}
}
