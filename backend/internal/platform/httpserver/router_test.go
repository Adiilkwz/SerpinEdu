package httpserver

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newTestRouter() *Router {
	router := NewRouter(nil)
	router.HandleFunc(http.MethodGet, "/ping", Public(), func(w http.ResponseWriter, _ *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]string{"answer": "pong"})
	})
	return router
}

func serve(h http.Handler, method, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	return rec
}

func decodeError(t *testing.T, rec *httptest.ResponseRecorder) errorPayload {
	t.Helper()
	var body errorBody
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return body.Error
}

func TestRouterServesRouteUnderBasePath(t *testing.T) {
	rec := serve(newTestRouter(), http.MethodGet, "/api/v1/ping")

	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, want 200", rec.Code)
	}
	if want := `{"answer":"pong"}` + "\n"; rec.Body.String() != want {
		t.Errorf("got %s", rec.Body.String())
	}
}

func TestRouterUnknownPathReturnsNotFound(t *testing.T) {
	rec := serve(newTestRouter(), http.MethodGet, "/api/v1/unknown")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status %d, want 404", rec.Code)
	}
	if e := decodeError(t, rec); e.Code != CodeNotFound {
		t.Errorf("code %q", e.Code)
	}
}

func TestRouterPathWithoutBasePathReturnsNotFound(t *testing.T) {
	rec := serve(newTestRouter(), http.MethodGet, "/ping")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status %d, want 404", rec.Code)
	}
}

func TestRouterWrongMethodReturnsMethodNotAllowed(t *testing.T) {
	rec := serve(newTestRouter(), http.MethodPost, "/api/v1/ping")

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status %d, want 405", rec.Code)
	}
	if allow := rec.Header().Get("Allow"); allow != "GET, HEAD" {
		t.Errorf("Allow %q", allow)
	}
	if e := decodeError(t, rec); e.Code != CodeMethodNotAllowed {
		t.Errorf("code %q", e.Code)
	}
}
