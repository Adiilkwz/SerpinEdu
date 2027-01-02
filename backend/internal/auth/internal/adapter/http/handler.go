package http

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/auth/internal/domain"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/httpserver"
)

const (
	codeValidationError     = "validation_error"
	codeInvalidCredentials  = "invalid_credentials"
	codeInvalidRefreshToken = "invalid_refresh_token"

	refreshCookie = "refresh_token"
	cookiePath    = httpserver.BasePath + "/auth"

	maxBodyBytes = 16 << 10
)

type UseCases interface {
	LogIn(ctx context.Context, email, password string) (domain.Session, error)
	Refresh(ctx context.Context, refreshToken string) (domain.Session, error)
	LogOut(ctx context.Context, refreshToken string) error
}

type Handler struct {
	uc           UseCases
	reg          Registrations
	secureCookie bool
	logger       *slog.Logger
}

// NewHandler creates the handlers. With secureCookie the browser sends the refresh token
// only over HTTPS (NFR-SEC-07).
func NewHandler(uc UseCases, reg Registrations, secureCookie bool, logger *slog.Logger) *Handler {
	return &Handler{uc: uc, reg: reg, secureCookie: secureCookie, logger: logger}
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type sessionUser struct {
	ID   string `json:"id"`
	Role string `json:"role"`
}

type tokenResponse struct {
	AccessToken          string       `json:"access_token"`
	AccessTokenExpiresIn int          `json:"access_token_expires_in"`
	User                 *sessionUser `json:"user,omitempty"`
}

// LogIn handles POST /auth/login.
func (h *Handler) LogIn(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if !decode(w, r, &req) {
		return
	}
	req.Email = strings.TrimSpace(req.Email)
	if details := req.validate(); len(details) > 0 {
		writeValidationError(w, details...)
		return
	}

	session, err := h.uc.LogIn(r.Context(), req.Email, req.Password)
	if errors.Is(err, domain.ErrInvalidCredentials) {
		httpserver.WriteError(w, http.StatusUnauthorized, codeInvalidCredentials, "The email or password is incorrect.")
		return
	}
	if err != nil {
		h.internalError(w, "log in", err)
		return
	}
	h.writeSession(w, session, &sessionUser{ID: session.UserID, Role: session.Role})
}

// Refresh handles POST /auth/refresh.
func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	session, err := h.uc.Refresh(r.Context(), refreshToken(r))
	if errors.Is(err, domain.ErrInvalidRefreshToken) {
		writeInvalidRefreshToken(w)
		return
	}
	if err != nil {
		h.internalError(w, "refresh the access token", err)
		return
	}
	h.writeSession(w, session, nil)
}

// LogOut handles POST /auth/logout.
func (h *Handler) LogOut(w http.ResponseWriter, r *http.Request) {
	err := h.uc.LogOut(r.Context(), refreshToken(r))
	if errors.Is(err, domain.ErrInvalidRefreshToken) {
		writeInvalidRefreshToken(w)
		return
	}
	if err != nil {
		h.internalError(w, "log out", err)
		return
	}
	h.setCookie(w, "", -1)
	w.WriteHeader(http.StatusNoContent)
}

func (req loginRequest) validate() []httpserver.FieldError {
	var details []httpserver.FieldError
	switch {
	case req.Email == "":
		details = append(details, httpserver.FieldError{Field: "email", Code: "required"})
	case strings.ContainsRune(req.Email, 0): // PostgreSQL does not accept this character
		details = append(details, httpserver.FieldError{Field: "email", Code: "invalid_format"})
	}
	if req.Password == "" {
		details = append(details, httpserver.FieldError{Field: "password", Code: "required"})
	}
	return details
}

func (h *Handler) writeSession(w http.ResponseWriter, s domain.Session, u *sessionUser) {
	h.setCookie(w, s.RefreshToken, int(s.RefreshExpiresIn/time.Second))
	w.Header().Set("Cache-Control", "no-store")
	httpserver.WriteJSON(w, http.StatusOK, tokenResponse{
		AccessToken:          s.AccessToken,
		AccessTokenExpiresIn: int(s.AccessExpiresIn / time.Second),
		User:                 u,
	})
}

func (h *Handler) setCookie(w http.ResponseWriter, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookie,
		Value:    value,
		Path:     cookiePath,
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   h.secureCookie,
		SameSite: http.SameSiteStrictMode,
	})
}

func (h *Handler) internalError(w http.ResponseWriter, action string, err error) {
	h.logger.Error(action, "error", err)
	httpserver.WriteError(w, http.StatusInternalServerError, httpserver.CodeInternalError, "Internal server error.")
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(v); err != nil {
		writeValidationError(w)
		return false
	}
	return true
}

func refreshToken(r *http.Request) string {
	c, err := r.Cookie(refreshCookie)
	if err != nil {
		return ""
	}
	return c.Value
}

func writeValidationError(w http.ResponseWriter, details ...httpserver.FieldError) {
	httpserver.WriteError(w, http.StatusBadRequest, codeValidationError, "The request contains invalid fields.", details...)
}

func writeInvalidRefreshToken(w http.ResponseWriter) {
	httpserver.WriteError(w, http.StatusUnauthorized, codeInvalidRefreshToken, "Your session has expired. Log in again.")
}
