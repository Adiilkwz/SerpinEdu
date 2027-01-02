// Package http contains the HTTP handlers of learning (backend/api/openapi.yaml, tag
// Learning).
package http

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"time"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/learning/internal/domain"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/learning/internal/usecase"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/httpserver"
)

// Error codes of the API contract used by learning.
const (
	codeUnauthorized         = "unauthorized"
	codeNotEnrolled          = "not_enrolled"
	codeLessonNotCompletable = "lesson_not_completable"
)

// CurrentUserFunc returns the ID and the role of the user who sent the request; ok is false
// if the request has no valid access token.
type CurrentUserFunc func(r *http.Request) (userID, role string, ok bool)

// UseCases is the part of the learning use cases the handlers call.
type UseCases interface {
	Lesson(ctx context.Context, userID, role, lessonID string) (usecase.Lesson, error)
	Complete(ctx context.Context, studentID, lessonID string) (usecase.CompletionResult, error)
}

// Handler serves the learning endpoints.
type Handler struct {
	uc          UseCases
	currentUser CurrentUserFunc
	logger      *slog.Logger
}

// NewHandler creates the handlers.
func NewHandler(uc UseCases, currentUser CurrentUserFunc, logger *slog.Logger) *Handler {
	return &Handler{uc: uc, currentUser: currentUser, logger: logger}
}

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// request reads the acting user and the lesson ID; it writes the error and returns false
// if the request cannot go on.
func (h *Handler) request(w http.ResponseWriter, r *http.Request) (userID, role, lessonID string, ok bool) {
	userID, role, ok = h.currentUser(r)
	if !ok {
		httpserver.WriteError(w, http.StatusUnauthorized, codeUnauthorized, "Log in to continue.")
		return "", "", "", false
	}
	lessonID = r.PathValue("lesson_id")
	if !uuidPattern.MatchString(lessonID) {
		httpserver.WriteError(w, http.StatusNotFound, httpserver.CodeNotFound, "The requested resource was not found.")
		return "", "", "", false
	}
	return userID, role, lessonID, true
}

type lessonRefJSON struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

func refJSON(r *usecase.LessonRef) *lessonRefJSON {
	if r == nil {
		return nil
	}
	return &lessonRefJSON{ID: r.ID, Title: r.Title}
}

// GetLesson handles GET /lessons/{lesson_id} (getLesson).
func (h *Handler) GetLesson(w http.ResponseWriter, r *http.Request) {
	userID, role, lessonID, ok := h.request(w, r)
	if !ok {
		return
	}
	l, err := h.uc.Lesson(r.Context(), userID, role, lessonID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, struct {
		ID             string         `json:"id"`
		CourseID       string         `json:"course_id"`
		ModuleID       string         `json:"module_id"`
		Title          string         `json:"title"`
		Type           string         `json:"type"`
		VideoURL       *string        `json:"video_url"`
		TextContent    *string        `json:"text_content"`
		Completed      bool           `json:"completed"`
		PreviousLesson *lessonRefJSON `json:"previous_lesson"`
		NextLesson     *lessonRefJSON `json:"next_lesson"`
	}{
		ID: l.ID, CourseID: l.CourseID, ModuleID: l.ModuleID, Title: l.Title, Type: l.Type,
		VideoURL: l.VideoURL, TextContent: l.TextContent, Completed: l.Completed,
		PreviousLesson: refJSON(l.Previous), NextLesson: refJSON(l.Next),
	})
}

type progressJSON struct {
	Completed int `json:"completed"`
	Total     int `json:"total"`
	Percent   int `json:"percent"`
}

type achievementJSON struct {
	Code string `json:"code"`
	Name struct {
		EN string `json:"en"`
		RU string `json:"ru"`
	} `json:"name"`
}

type gamificationJSON struct {
	XPAwarded   int `json:"xp_awarded"`
	XPTotal     int `json:"xp_total"`
	Level       int `json:"level"`
	NextLevelXP int `json:"next_level_xp"`
	Streak      struct {
		Current      int  `json:"current"`
		TodayCounted bool `json:"today_counted"`
	} `json:"streak"`
	AchievementsUnlocked []achievementJSON `json:"achievements_unlocked"`
}

// CompleteLesson handles POST /lessons/{lesson_id}/complete (completeLesson).
func (h *Handler) CompleteLesson(w http.ResponseWriter, r *http.Request) {
	userID, _, lessonID, ok := h.request(w, r)
	if !ok {
		return
	}
	res, err := h.uc.Complete(r.Context(), userID, lessonID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	g := gamificationJSON{
		XPAwarded: res.Gamification.XPAwarded, XPTotal: res.Gamification.XPTotal,
		Level: res.Gamification.Level, NextLevelXP: res.Gamification.NextLevelXP,
		AchievementsUnlocked: make([]achievementJSON, 0, len(res.Gamification.Achievements)),
	}
	g.Streak.Current, g.Streak.TodayCounted = res.Gamification.StreakCurrent, res.Gamification.TodayCounted
	for _, a := range res.Gamification.Achievements {
		var aj achievementJSON
		aj.Code, aj.Name.EN, aj.Name.RU = a.Code, a.NameEN, a.NameRU
		g.AchievementsUnlocked = append(g.AchievementsUnlocked, aj)
	}
	httpserver.WriteJSON(w, http.StatusOK, struct {
		LessonID       string           `json:"lesson_id"`
		CompletedAt    time.Time        `json:"completed_at"`
		CourseProgress progressJSON     `json:"course_progress"`
		Gamification   gamificationJSON `json:"gamification"`
	}{
		LessonID: res.LessonID, CompletedAt: res.CompletedAt.UTC(),
		CourseProgress: progressJSON{Completed: res.Progress.Completed, Total: res.Progress.Total,
			Percent: res.Progress.Percent()},
		Gamification: g,
	})
}

// writeError turns an error of the use cases into a response of the API.
func (h *Handler) writeError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		httpserver.WriteError(w, http.StatusNotFound, httpserver.CodeNotFound, "The requested resource was not found.")
	case errors.Is(err, domain.ErrNotEnrolled):
		httpserver.WriteError(w, http.StatusForbidden, codeNotEnrolled, "Enrol in the course to open its lessons.")
	case errors.Is(err, domain.ErrNotCompletable):
		httpserver.WriteError(w, http.StatusConflict, codeLessonNotCompletable,
			"A test lesson is completed by passing the test.")
	default:
		h.logger.Error("learning request failed", "method", r.Method, "path", r.URL.Path, "error", err)
		httpserver.WriteError(w, http.StatusInternalServerError, httpserver.CodeInternalError, "Internal server error.")
	}
}
