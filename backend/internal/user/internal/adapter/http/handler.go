package http

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/httpserver"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/user/internal/domain"
)

type UseCases interface {
	ByID(ctx context.Context, id string) (domain.User, error)
}

type Handler struct {
	uc     UseCases
	logger *slog.Logger
}

func NewHandler(uc UseCases, logger *slog.Logger) *Handler {
	return &Handler{uc: uc, logger: logger}
}

type currentUser struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	Email             string `json:"email"`
	Role              string `json:"role"`
	EmailConfirmed    bool   `json:"email_confirmed"`
	InterfaceLanguage string `json:"interface_language"`
	TimeZone          string `json:"time_zone"`
}

func (h *Handler) GetCurrentUser(w http.ResponseWriter, r *http.Request) {
	id, ok := httpserver.CurrentUserID(r)
	if !ok {
		writeUnauthorized(w)
		return
	}
	u, err := h.uc.ByID(r.Context(), id)
	if errors.Is(err, domain.ErrNotFound) {
		// The token is valid, but the account no longer exists.
		writeUnauthorized(w)
		return
	}
	if err != nil {
		h.logger.Error("get the current user", "error", err)
		httpserver.WriteError(w, http.StatusInternalServerError, httpserver.CodeInternalError, "Internal server error.")
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, currentUser(u))
}

func writeUnauthorized(w http.ResponseWriter) {
	httpserver.WriteError(w, http.StatusUnauthorized, httpserver.CodeUnauthorized, "Log in to continue.")
}
