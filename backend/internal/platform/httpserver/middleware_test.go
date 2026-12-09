package httpserver

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"testing"
)

// newBufferLogger returns a logger that writes JSON records into buf.
func newBufferLogger(buf *bytes.Buffer) *slog.Logger {
	return slog.New(slog.NewJSONHandler(buf, nil))
}

func TestLoggingRecordsMethodPathAndStatus(t *testing.T) {
	var buf bytes.Buffer
	h := withLogging(newBufferLogger(&buf), newTestRouter())

	serve(h, http.MethodGet, "/api/v1/unknown")

	var record map[string]any
	if err := json.Unmarshal(buf.Bytes(), &record); err != nil {
		t.Fatalf("log is not JSON: %v (%s)", err, buf.String())
	}
	if record["method"] != "GET" || record["path"] != "/api/v1/unknown" || record["status"] != float64(http.StatusNotFound) {
		t.Errorf("unexpected log record %v", record)
	}
}

func TestLoggingDefaultsStatusTo200(t *testing.T) {
	var buf bytes.Buffer
	h := withLogging(newBufferLogger(&buf), http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))

	serve(h, http.MethodGet, "/")

	var record map[string]any
	if err := json.Unmarshal(buf.Bytes(), &record); err != nil {
		t.Fatalf("log is not JSON: %v", err)
	}
	if record["status"] != float64(http.StatusOK) {
		t.Errorf("status %v, want 200", record["status"])
	}
}

func TestRecoveryTurnsPanicIntoInternalError(t *testing.T) {
	var buf bytes.Buffer
	h := withRecovery(newBufferLogger(&buf), http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("boom")
	}))

	rec := serve(h, http.MethodGet, "/api/v1/anything")

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status %d, want 500", rec.Code)
	}
	if e := decodeError(t, rec); e.Code != CodeInternalError {
		t.Errorf("code %q", e.Code)
	}
	if !bytes.Contains(buf.Bytes(), []byte("panic in handler")) {
		t.Errorf("panic was not logged: %s", buf.String())
	}
}
