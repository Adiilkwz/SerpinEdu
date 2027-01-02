package http

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/auth/internal/domain"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/httpserver"
)

const (
	codeEmailTaken            = "email_already_registered"
	codeEmailAlreadyConfirmed = "email_already_confirmed"
	codeInvalidEmailToken     = "invalid_or_expired_token"
	codeTooManyRequests       = "too_many_requests"
)

type Registrations interface {
	Register(ctx context.Context, r domain.Registration) (userID string, err error)
	ConfirmEmail(ctx context.Context, token string) error
	ResendConfirmation(ctx context.Context, userID string) (wait time.Duration, err error)
}

type registerRequest struct {
	Name              string `json:"name"`
	Email             string `json:"email"`
	Password          string `json:"password"`
	InterfaceLanguage string `json:"interface_language"`
	TimeZone          string `json:"time_zone"`
}

type registeredUser struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Email          string `json:"email"`
	Role           string `json:"role"`
	EmailConfirmed bool   `json:"email_confirmed"`
}

type registerResponse struct {
	User    registeredUser `json:"user"`
	Message string         `json:"message"`
}

// Register handles POST /auth/register.
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if !decode(w, r, &req) {
		return
	}
	reg := domain.Registration(req)
	reg.Normalize()
	if errs := reg.Validate(); len(errs) > 0 {
		details := make([]httpserver.FieldError, len(errs))
		for i, e := range errs {
			details[i] = httpserver.FieldError{Field: e.Field, Code: e.Code}
		}
		writeValidationError(w, details...)
		return
	}

	id, err := h.reg.Register(r.Context(), reg)
	if errors.Is(err, domain.ErrEmailTaken) {
		httpserver.WriteError(w, http.StatusConflict, codeEmailTaken, "An account with this email already exists.")
		return
	}
	if err != nil {
		h.internalError(w, "register", err)
		return
	}
	httpserver.WriteJSON(w, http.StatusCreated, registerResponse{
		User:    registeredUser{ID: id, Name: reg.Name, Email: reg.Email, Role: "student"},
		Message: "Confirmation link sent to " + reg.Email,
	})
}

// ConfirmEmail handles POST /auth/confirm-email.
func (h *Handler) ConfirmEmail(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Token string `json:"token"`
	}
	if !decode(w, r, &req) {
		return
	}
	if req.Token == "" {
		writeValidationError(w, httpserver.FieldError{Field: "token", Code: "required"})
		return
	}
	err := h.reg.ConfirmEmail(r.Context(), req.Token)
	if errors.Is(err, domain.ErrInvalidEmailToken) {
		httpserver.WriteError(w, http.StatusBadRequest, codeInvalidEmailToken, "The confirmation link is invalid or has expired.")
		return
	}
	if err != nil {
		h.internalError(w, "confirm the email", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ResendConfirmation handles POST /auth/confirm-email/resend.
func (h *Handler) ResendConfirmation(w http.ResponseWriter, r *http.Request) {
	userID, ok := httpserver.CurrentUserID(r)
	if !ok {
		writeUnauthorized(w)
		return
	}
	wait, err := h.reg.ResendConfirmation(r.Context(), userID)
	switch {
	case errors.Is(err, domain.ErrAccountNotFound):
		writeUnauthorized(w)
	case errors.Is(err, domain.ErrEmailAlreadyConfirmed):
		httpserver.WriteError(w, http.StatusConflict, codeEmailAlreadyConfirmed, "The email is already confirmed.")
	case err != nil:
		h.internalError(w, "resend the confirmation email", err)
	case wait > 0:
		seconds := int((wait + time.Second - 1) / time.Second)
		w.Header().Set("Retry-After", strconv.Itoa(seconds))
		httpserver.WriteError(w, http.StatusTooManyRequests, codeTooManyRequests, "Too many attempts. Try again in a minute.")
	default:
		w.WriteHeader(http.StatusAccepted)
	}
}

func writeUnauthorized(w http.ResponseWriter) {
	httpserver.WriteError(w, http.StatusUnauthorized, httpserver.CodeUnauthorized, "Log in to continue.")
}
