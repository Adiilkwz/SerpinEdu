// Package http contains the HTTP handlers of the course builder for authors
// (backend/api/openapi.yaml, tag Authoring).
package http

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"time"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/course/internal/domain"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/course/internal/usecase"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/httpserver"
)

// Error codes of the API contract used by the course builder.
const (
	codeValidationError   = "validation_error"
	codeUnauthorized      = "unauthorized"
	codeForbidden         = "forbidden"
	codeCourseNotEditable = "course_not_editable"
	codeCourseNotReady    = "course_not_ready"
	codeFileTooLarge      = "file_too_large"
	codeUnsupportedMedia  = "unsupported_media_type"
)

// maxBodyBytes limits a JSON request; the longest field, the text of a lesson, is at most
// 50,000 characters.
const maxBodyBytes = 1 << 20

// CurrentUserFunc returns the ID of the user who sent the request; ok is false if the
// request has no valid access token. In the API it is httpserver.CurrentUserID.
type CurrentUserFunc func(r *http.Request) (userID string, ok bool)

// CoverURLFunc returns the address of a cover image that the browser can open
// (ADR-0010), or "" if there is none.
type CoverURLFunc func(objectKey string) string

// UseCases is the part of the authoring use cases the handlers call.
type UseCases interface {
	CreateCourse(ctx context.Context, authorID string, in usecase.CourseInput) (usecase.AuthorCourse, error)
	GetCourse(ctx context.Context, authorID, courseID string) (usecase.AuthorCourse, error)
	UpdateCourse(ctx context.Context, authorID, courseID string, change domain.CourseChange) (usecase.AuthorCourse, error)
	AddModule(ctx context.Context, authorID, courseID, title string) (domain.Module, error)
	RenameModule(ctx context.Context, authorID, moduleID, title string) (domain.Module, error)
	DeleteModule(ctx context.Context, authorID, moduleID string) error
	AddLesson(ctx context.Context, authorID, moduleID string, in usecase.LessonInput) (domain.Lesson, error)
	UpdateLesson(ctx context.Context, authorID, lessonID string, change domain.LessonChange) (domain.Lesson, error)
	DeleteLesson(ctx context.Context, authorID, lessonID string) error
	ReorderStructure(ctx context.Context, authorID, courseID string, s domain.Structure) (usecase.AuthorCourse, error)
	Submit(ctx context.Context, authorID, courseID string) (string, error)
}

// CoverUseCase uploads cover images.
type CoverUseCase interface {
	Upload(ctx context.Context, authorID, courseID string, data []byte) (string, error)
}

// Handler serves the endpoints of the course builder.
type Handler struct {
	uc          UseCases
	covers      CoverUseCase
	currentUser CurrentUserFunc
	coverURL    CoverURLFunc
	logger      *slog.Logger
}

// NewHandler creates the handlers.
func NewHandler(uc UseCases, covers CoverUseCase, currentUser CurrentUserFunc, coverURL CoverURLFunc,
	logger *slog.Logger) *Handler {
	return &Handler{uc: uc, covers: covers, currentUser: currentUser, coverURL: coverURL, logger: logger}
}

// uuidPattern matches the IDs in paths. A malformed ID cannot belong to any course, so it
// gives 404 like an unknown one.
var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// request reads the acting user and a path ID. It writes the error and returns false if
// the request cannot go on.
func (h *Handler) request(w http.ResponseWriter, r *http.Request, pathParam string) (userID, id string, ok bool) {
	userID, ok = h.currentUser(r)
	if !ok {
		httpserver.WriteError(w, http.StatusUnauthorized, codeUnauthorized, "Log in to continue.")
		return "", "", false
	}
	if pathParam != "" {
		id = r.PathValue(pathParam)
		if !uuidPattern.MatchString(id) {
			httpserver.WriteError(w, http.StatusNotFound, httpserver.CodeNotFound, "The requested resource was not found.")
			return "", "", false
		}
	}
	return userID, id, true
}

// CreateCourse handles POST /author/courses.
func (h *Handler) CreateCourse(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := h.request(w, r, "")
	if !ok {
		return
	}
	var body struct {
		Title          string     `json:"title"`
		Category       string     `json:"category"`
		Description    *string    `json:"description"`
		Level          *string    `json:"level"`
		Language       *string    `json:"language"`
		TargetAudience *string    `json:"target_audience"`
		Price          *moneyJSON `json:"price"`
	}
	if !decode(w, r, &body) {
		return
	}
	course, err := h.uc.CreateCourse(r.Context(), userID, usecase.CourseInput{
		Title: body.Title, Category: body.Category, Description: body.Description, Level: body.Level,
		Language: body.Language, TargetAudience: body.TargetAudience, Price: body.Price.toDomain(),
	})
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusCreated, h.authorCourse(course))
}

// GetCourse handles GET /author/courses/{course_id}.
func (h *Handler) GetCourse(w http.ResponseWriter, r *http.Request) {
	userID, courseID, ok := h.request(w, r, "course_id")
	if !ok {
		return
	}
	course, err := h.uc.GetCourse(r.Context(), userID, courseID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, h.authorCourse(course))
}

// UpdateCourse handles PATCH /author/courses/{course_id}. Only the sent fields change;
// a field sent as null is cleared.
func (h *Handler) UpdateCourse(w http.ResponseWriter, r *http.Request) {
	userID, courseID, ok := h.request(w, r, "course_id")
	if !ok {
		return
	}
	var raw map[string]json.RawMessage
	if !decode(w, r, &raw) {
		return
	}
	var change domain.CourseChange
	var p domain.Problems
	optionalString(&p, raw, "title", &change.Title)
	optionalString(&p, raw, "category", &change.Category)
	optionalString(&p, raw, "description", &change.Description)
	optionalString(&p, raw, "level", &change.Level)
	optionalString(&p, raw, "language", &change.Language)
	optionalString(&p, raw, "target_audience", &change.TargetAudience)
	if v, sent := raw["price"]; sent {
		change.Price.Set = true
		var m *moneyJSON
		if err := json.Unmarshal(v, &m); err != nil {
			p.Add("price", domain.CodeInvalidFormat)
		}
		change.Price.Value = m.toDomain()
	}
	if err := p.Err(); err != nil {
		h.writeError(w, r, err)
		return
	}
	course, err := h.uc.UpdateCourse(r.Context(), userID, courseID, change)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, h.authorCourse(course))
}

type titleBody struct {
	Title string `json:"title"`
}

// CreateModule handles POST /author/courses/{course_id}/modules.
func (h *Handler) CreateModule(w http.ResponseWriter, r *http.Request) {
	userID, courseID, ok := h.request(w, r, "course_id")
	if !ok {
		return
	}
	var body titleBody
	if !decode(w, r, &body) {
		return
	}
	m, err := h.uc.AddModule(r.Context(), userID, courseID, body.Title)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusCreated, moduleToJSON(m))
}

// UpdateModule handles PATCH /author/modules/{module_id}.
func (h *Handler) UpdateModule(w http.ResponseWriter, r *http.Request) {
	userID, moduleID, ok := h.request(w, r, "module_id")
	if !ok {
		return
	}
	var body titleBody
	if !decode(w, r, &body) {
		return
	}
	m, err := h.uc.RenameModule(r.Context(), userID, moduleID, body.Title)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, moduleToJSON(m))
}

// DeleteModule handles DELETE /author/modules/{module_id}.
func (h *Handler) DeleteModule(w http.ResponseWriter, r *http.Request) {
	userID, moduleID, ok := h.request(w, r, "module_id")
	if !ok {
		return
	}
	if err := h.uc.DeleteModule(r.Context(), userID, moduleID); err != nil {
		h.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// CreateLesson handles POST /author/modules/{module_id}/lessons.
func (h *Handler) CreateLesson(w http.ResponseWriter, r *http.Request) {
	userID, moduleID, ok := h.request(w, r, "module_id")
	if !ok {
		return
	}
	var body struct {
		Title       string  `json:"title"`
		Type        string  `json:"type"`
		VideoURL    *string `json:"video_url"`
		TextContent *string `json:"text_content"`
	}
	if !decode(w, r, &body) {
		return
	}
	l, err := h.uc.AddLesson(r.Context(), userID, moduleID, usecase.LessonInput{
		Title: body.Title, Type: body.Type, VideoURL: body.VideoURL, TextContent: body.TextContent,
	})
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusCreated, lessonToJSON(l))
}

// UpdateLesson handles PATCH /author/lessons/{lesson_id}.
func (h *Handler) UpdateLesson(w http.ResponseWriter, r *http.Request) {
	userID, lessonID, ok := h.request(w, r, "lesson_id")
	if !ok {
		return
	}
	var raw map[string]json.RawMessage
	if !decode(w, r, &raw) {
		return
	}
	// None of these fields can be cleared, so null is not accepted.
	var change domain.LessonChange
	var p domain.Problems
	change.Title = requiredString(&p, raw, "title")
	change.Type = requiredString(&p, raw, "type")
	change.VideoURL = requiredString(&p, raw, "video_url")
	change.TextContent = requiredString(&p, raw, "text_content")
	if err := p.Err(); err != nil {
		h.writeError(w, r, err)
		return
	}
	l, err := h.uc.UpdateLesson(r.Context(), userID, lessonID, change)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, lessonToJSON(l))
}

// DeleteLesson handles DELETE /author/lessons/{lesson_id}.
func (h *Handler) DeleteLesson(w http.ResponseWriter, r *http.Request) {
	userID, lessonID, ok := h.request(w, r, "lesson_id")
	if !ok {
		return
	}
	if err := h.uc.DeleteLesson(r.Context(), userID, lessonID); err != nil {
		h.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ReorderStructure handles PUT /author/courses/{course_id}/structure.
func (h *Handler) ReorderStructure(w http.ResponseWriter, r *http.Request) {
	userID, courseID, ok := h.request(w, r, "course_id")
	if !ok {
		return
	}
	var body struct {
		Modules *[]struct {
			ID        string    `json:"id"`
			LessonIDs *[]string `json:"lesson_ids"`
		} `json:"modules"`
	}
	if !decode(w, r, &body) {
		return
	}
	var p domain.Problems
	if body.Modules == nil {
		p.Add("modules", domain.CodeRequired)
	}
	var s domain.Structure
	if body.Modules != nil {
		for i, m := range *body.Modules {
			if m.LessonIDs == nil {
				p.Add(indexField("modules[%d].lesson_ids", i), domain.CodeRequired)
				continue
			}
			s = append(s, domain.StructureModule{ID: m.ID, LessonIDs: *m.LessonIDs})
		}
	}
	if err := p.Err(); err != nil {
		h.writeError(w, r, err)
		return
	}
	course, err := h.uc.ReorderStructure(r.Context(), userID, courseID, s)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, h.authorCourse(course))
}

// writeError turns an error of the use cases into a response of the API.
func (h *Handler) writeError(w http.ResponseWriter, r *http.Request, err error) {
	var verr *domain.ValidationError
	var notReady *domain.NotReadyError
	switch {
	case errors.As(err, &notReady):
		details := make([]httpserver.FieldError, 0, len(notReady.Fields))
		for _, f := range notReady.Fields {
			details = append(details, httpserver.FieldError{Field: f.Field, Code: f.Code})
		}
		httpserver.WriteError(w, http.StatusConflict, codeCourseNotReady,
			"The course is not ready for moderation.", details...)
	case errors.As(err, &verr):
		details := make([]httpserver.FieldError, 0, len(verr.Fields))
		for _, f := range verr.Fields {
			details = append(details, httpserver.FieldError{Field: f.Field, Code: f.Code})
		}
		httpserver.WriteError(w, http.StatusBadRequest, codeValidationError,
			"The request contains invalid fields.", details...)
	case errors.Is(err, domain.ErrNotFound):
		httpserver.WriteError(w, http.StatusNotFound, httpserver.CodeNotFound, "The requested resource was not found.")
	case errors.Is(err, domain.ErrForbidden):
		httpserver.WriteError(w, http.StatusForbidden, codeForbidden, "You do not have permission to perform this action.")
	case errors.Is(err, domain.ErrCoverFileMissing):
		httpserver.WriteError(w, http.StatusBadRequest, codeValidationError, "The request contains invalid fields.",
			httpserver.FieldError{Field: "file", Code: domain.CodeRequired})
	case errors.Is(err, domain.ErrFileTooLarge):
		httpserver.WriteError(w, http.StatusRequestEntityTooLarge, codeFileTooLarge,
			"The cover image must not be larger than 5 MB.")
	case errors.Is(err, domain.ErrUnsupportedMedia):
		httpserver.WriteError(w, http.StatusUnsupportedMediaType, codeUnsupportedMedia,
			"The cover image must be a JPEG or PNG file.")
	case errors.Is(err, domain.ErrNotEditable):
		httpserver.WriteError(w, http.StatusConflict, codeCourseNotEditable,
			"The course is pending review or published and cannot be changed.")
	default:
		h.logger.Error("course request failed", "method", r.Method, "path", r.URL.Path, "error", err)
		httpserver.WriteError(w, http.StatusInternalServerError, httpserver.CodeInternalError, "Internal server error.")
	}
}

// decode reads a JSON body into v. A body that is not valid JSON, or a field of a wrong
// type, gives 400 validation_error.
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(v)
	if err == nil {
		return true
	}
	var typeErr *json.UnmarshalTypeError
	var details []httpserver.FieldError
	if errors.As(err, &typeErr) && typeErr.Field != "" {
		details = append(details, httpserver.FieldError{Field: typeErr.Field, Code: domain.CodeInvalidFormat})
	}
	message := "The request contains invalid fields."
	if errors.Is(err, io.EOF) {
		message = "The request body is empty."
	}
	httpserver.WriteError(w, http.StatusBadRequest, codeValidationError, message, details...)
	return false
}

// optionalString reads a field that may be absent, null or a string.
func optionalString(p *domain.Problems, raw map[string]json.RawMessage, field string, out *domain.Optional[string]) {
	v, sent := raw[field]
	if !sent {
		return
	}
	out.Set = true
	if err := json.Unmarshal(v, &out.Value); err != nil {
		p.Add(field, domain.CodeInvalidFormat)
	}
}

// requiredString reads a field that may be absent or a string, but not null.
func requiredString(p *domain.Problems, raw map[string]json.RawMessage, field string) *string {
	v, sent := raw[field]
	if !sent {
		return nil
	}
	var s *string
	if err := json.Unmarshal(v, &s); err != nil {
		p.Add(field, domain.CodeInvalidFormat)
		return nil
	}
	if s == nil {
		p.Add(field, domain.CodeRequired)
	}
	return s
}

type moneyJSON struct {
	Amount   int    `json:"amount"`
	Currency string `json:"currency"`
}

func (m *moneyJSON) toDomain() *domain.Price {
	if m == nil {
		return nil
	}
	return &domain.Price{AmountCents: m.Amount, Currency: m.Currency}
}

type lessonJSON struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Type        string  `json:"type"`
	VideoURL    *string `json:"video_url"`
	TextContent *string `json:"text_content"`
}

type moduleJSON struct {
	ID      string       `json:"id"`
	Title   string       `json:"title"`
	Lessons []lessonJSON `json:"lessons"`
}

type authorCourseJSON struct {
	ID                string       `json:"id"`
	Status            string       `json:"status"`
	ModerationComment *string      `json:"moderation_comment"`
	Title             string       `json:"title"`
	Description       *string      `json:"description"`
	Category          string       `json:"category"`
	Level             *string      `json:"level"`
	Language          *string      `json:"language"`
	TargetAudience    *string      `json:"target_audience"`
	Price             *moneyJSON   `json:"price"`
	CoverURL          *string      `json:"cover_url"`
	CreatedAt         time.Time    `json:"created_at"`
	UpdatedAt         time.Time    `json:"updated_at"`
	Modules           []moduleJSON `json:"modules"`
}

func lessonToJSON(l domain.Lesson) lessonJSON {
	return lessonJSON{ID: l.ID, Title: l.Title, Type: l.Type, VideoURL: l.VideoURL, TextContent: l.TextContent}
}

func moduleToJSON(m domain.Module) moduleJSON {
	out := moduleJSON{ID: m.ID, Title: m.Title, Lessons: make([]lessonJSON, 0, len(m.Lessons))}
	for _, l := range m.Lessons {
		out.Lessons = append(out.Lessons, lessonToJSON(l))
	}
	return out
}

func (h *Handler) authorCourse(c usecase.AuthorCourse) authorCourseJSON {
	return authorCourseToJSON(c, h.coverURL)
}

func authorCourseToJSON(c usecase.AuthorCourse, coverURL CoverURLFunc) authorCourseJSON {
	out := authorCourseJSON{
		ID: c.ID, Status: c.Status, Title: c.Title, Description: c.Description,
		Category: c.CategorySlug, Level: c.Level, Language: c.Language,
		TargetAudience: c.TargetAudience,
		CreatedAt:      c.CreatedAt.UTC(), UpdatedAt: c.UpdatedAt.UTC(),
		Modules: make([]moduleJSON, 0, len(c.Modules)),
	}
	if c.ModerationComment != "" {
		comment := c.ModerationComment
		out.ModerationComment = &comment
	}
	if c.Price != nil {
		out.Price = &moneyJSON{Amount: c.Price.AmountCents, Currency: c.Price.Currency}
	}
	if c.CoverObjectKey != "" && coverURL != nil {
		if u := coverURL(c.CoverObjectKey); u != "" {
			out.CoverURL = &u
		}
	}
	for _, m := range c.Modules {
		out.Modules = append(out.Modules, moduleToJSON(m))
	}
	return out
}

func indexField(format string, i int) string {
	return fmt.Sprintf(format, i)
}
