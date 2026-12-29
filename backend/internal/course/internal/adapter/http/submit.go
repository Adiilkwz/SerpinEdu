package http

import (
	"net/http"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/httpserver"
)

// SubmitCourse handles POST /author/courses/{course_id}/submit (submitCourseForModeration).
func (h *Handler) SubmitCourse(w http.ResponseWriter, r *http.Request) {
	userID, courseID, ok := h.request(w, r, "course_id")
	if !ok {
		return
	}
	status, err := h.uc.Submit(r.Context(), userID, courseID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, struct {
		CourseID string `json:"course_id"`
		Status   string `json:"status"`
	}{courseID, status})
}
