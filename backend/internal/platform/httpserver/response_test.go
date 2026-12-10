package httpserver

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWriteJSON(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteJSON(rec, http.StatusCreated, map[string]string{"status": "ok"})

	if rec.Code != http.StatusCreated {
		t.Errorf("status %d, want 201", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type %q", ct)
	}
	if want := `{"status":"ok"}` + "\n"; rec.Body.String() != want {
		t.Errorf("got %s", rec.Body.String())
	}
}

func TestWriteErrorWithDetails(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteError(rec, http.StatusBadRequest, "validation_error", "The request contains invalid fields.",
		FieldError{Field: "password", Code: "too_short"})

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status %d, want 400", rec.Code)
	}
	want := `{"error":{"code":"validation_error","message":"The request contains invalid fields.","details":[{"field":"password","code":"too_short"}]}}` + "\n"
	if rec.Body.String() != want {
		t.Errorf("got %s", rec.Body.String())
	}
}

func TestWriteErrorWithoutDetailsOmitsField(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteError(rec, http.StatusNotFound, CodeNotFound, "The resource does not exist.")

	want := `{"error":{"code":"not_found","message":"The resource does not exist."}}` + "\n"
	if rec.Body.String() != want {
		t.Errorf("got %s", rec.Body.String())
	}
}
