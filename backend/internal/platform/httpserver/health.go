package httpserver

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

// healthTimeout limits the database check of the health endpoint.
const healthTimeout = 2 * time.Second

// Pinger checks that a dependency answers. *pgxpool.Pool implements it.
type Pinger interface {
	Ping(ctx context.Context) error
}

// HealthStatus is the response of GET /api/v1/health.
type HealthStatus struct {
	Status   string `json:"status"`
	Database string `json:"database"`
}

// Values of HealthStatus fields.
const (
	StatusOK          = "ok"
	StatusUnavailable = "unavailable"
)

// HealthHandler answers 200 when the database answers and 503 when it does not, so that
// Docker Compose and CI can wait until the API is ready.
func HealthHandler(db Pinger, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), healthTimeout)
		defer cancel()

		if err := db.Ping(ctx); err != nil {
			logger.Warn("health check: database is unavailable", "error", err)
			WriteJSON(w, http.StatusServiceUnavailable,
				HealthStatus{Status: StatusUnavailable, Database: StatusUnavailable})
			return
		}
		WriteJSON(w, http.StatusOK, HealthStatus{Status: StatusOK, Database: StatusOK})
	}
}
