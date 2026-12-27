package http

import (
	"errors"
	"io"
	"net/http"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/course/internal/domain"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/httpserver"
)

// coverFormField is the multipart field of the cover file (API contract).
const coverFormField = "file"

// multipartOverhead is the room for the multipart headers and other fields around the file.
const multipartOverhead = 64 * 1024

type coverJSON struct {
	CoverURL *string `json:"cover_url"`
}

// UploadCover handles PUT /author/courses/{course_id}/cover (multipart field "file").
func (h *Handler) UploadCover(w http.ResponseWriter, r *http.Request) {
	userID, courseID, ok := h.request(w, r, "course_id")
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, domain.MaxCoverBytes+multipartOverhead)
	data, err := readFormFile(r, coverFormField, domain.MaxCoverBytes)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	key, err := h.covers.Upload(r.Context(), userID, courseID, data)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	resp := coverJSON{}
	if h.coverURL != nil {
		if u := h.coverURL(key); u != "" {
			resp.CoverURL = &u
		}
	}
	httpserver.WriteJSON(w, http.StatusOK, resp)
}

// readFormFile reads one file field of a multipart request without keeping the other
// fields. A file larger than limit gives domain.ErrFileTooLarge; a request without the
// field gives domain.ErrCoverFileMissing.
func readFormFile(r *http.Request, field string, limit int64) ([]byte, error) {
	mr, err := r.MultipartReader()
	if err != nil {
		return nil, domain.ErrCoverFileMissing
	}
	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			return nil, domain.ErrCoverFileMissing
		}
		if err != nil {
			return nil, tooLargeOr(err, domain.ErrCoverFileMissing)
		}
		if part.FormName() != field || part.FileName() == "" {
			_ = part.Close()
			continue
		}
		data, err := io.ReadAll(io.LimitReader(part, limit+1))
		_ = part.Close()
		if err != nil {
			return nil, tooLargeOr(err, domain.ErrCoverFileMissing)
		}
		if int64(len(data)) > limit {
			return nil, domain.ErrFileTooLarge
		}
		return data, nil
	}
}

// tooLargeOr returns domain.ErrFileTooLarge if the request body went over its limit, and
// otherwise fallback.
func tooLargeOr(err, fallback error) error {
	var maxErr *http.MaxBytesError
	if errors.As(err, &maxErr) {
		return domain.ErrFileTooLarge
	}
	return fallback
}
