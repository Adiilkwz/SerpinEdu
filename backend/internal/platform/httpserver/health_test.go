package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

// fakePinger stands in for the database: it returns err from Ping.
type fakePinger struct {
	err error
}

func (f fakePinger) Ping(context.Context) error {
	return f.err
}

func healthRouter(db Pinger) *Router {
	router := NewRouter(nil)
	router.HandleFunc(http.MethodGet, "/health", Public(), HealthHandler(db, discardLogger))
	return router
}

func decodeHealth(t *testing.T, rec *httptest.ResponseRecorder) HealthStatus {
	t.Helper()
	var got HealthStatus
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return got
}

func TestHealthDatabaseAvailable(t *testing.T) {
	rec := serve(healthRouter(fakePinger{}), http.MethodGet, "/api/v1/health")

	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, want 200", rec.Code)
	}
	if got := decodeHealth(t, rec); got != (HealthStatus{Status: "ok", Database: "ok"}) {
		t.Errorf("got %+v", got)
	}
}

func TestHealthDatabaseUnavailable(t *testing.T) {
	rec := serve(healthRouter(fakePinger{err: errors.New("connection refused")}), http.MethodGet, "/api/v1/health")

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status %d, want 503", rec.Code)
	}
	if got := decodeHealth(t, rec); got != (HealthStatus{Status: "unavailable", Database: "unavailable"}) {
		t.Errorf("got %+v", got)
	}
}
