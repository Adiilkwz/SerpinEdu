// Package httpserver contains the HTTP server of the API: JSON responses and the error
// format, routing, logging of requests and the health endpoint. Authentication and role
// checks (NFR-SEC-03) are added by the authentication task.
package httpserver

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

// Error codes used by the platform itself. Modules define their own codes; all codes are
// listed in the description of backend/api/openapi.yaml.
const (
	CodeNotFound         = "not_found"
	CodeMethodNotAllowed = "method_not_allowed"
	CodeInternalError    = "internal_error"
)

// FieldError describes an error of a single request field.
type FieldError struct {
	Field string `json:"field"`
	Code  string `json:"code"`
}

type errorBody struct {
	Error errorPayload `json:"error"`
}

type errorPayload struct {
	Code    string       `json:"code"`
	Message string       `json:"message"`
	Details []FieldError `json:"details,omitempty"`
}

// WriteJSON writes v as a JSON response with the given status.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("write response", "err", err)
	}
}

// WriteError writes an error in the format of the API:
// {"error": {"code": "...", "message": "...", "details": [...]}}.
func WriteError(w http.ResponseWriter, status int, code, message string, details ...FieldError) {
	WriteJSON(w, status, errorBody{Error: errorPayload{
		Code:    code,
		Message: message,
		Details: details,
	}})
}
