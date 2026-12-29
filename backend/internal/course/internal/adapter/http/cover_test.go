package http

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/course/internal/domain"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/httpserver"
)

type fakeCovers struct {
	got []byte
}

func (f *fakeCovers) Upload(_ context.Context, _, _ string, data []byte) (string, error) {
	f.got = data
	if _, _, err := domain.CheckCover(data); err != nil {
		return "", err
	}
	return "covers/k.png", nil
}

func uploadCover(t *testing.T, field string, data []byte) (int, map[string]any, *fakeCovers) {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	_ = mw.WriteField("note", "ignored")
	if field != "" {
		fw, _ := mw.CreateFormFile(field, "cover.png")
		_, _ = fw.Write(data)
	}
	_ = mw.Close()

	covers := &fakeCovers{}
	coverURL := func(key string) string { return "http://localhost:9000/serpinedu-media/" + key }
	h := NewHandler(&fakeUseCases{}, covers, func(*http.Request) (string, bool) { return "a1", true }, coverURL,
		slog.New(slog.NewTextHandler(io.Discard, nil)))
	router := httpserver.NewRouter(nil)
	router.HandleFunc(http.MethodPut, "/author/courses/{course_id}/cover", httpserver.Public(), h.UploadCover)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/author/courses/"+courseID+"/cover", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out, covers
}

var pngBytes = []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1A, '\n', 1, 2, 3}

func TestFRAUT02_UploadCoverReturnsTheCoverURL(t *testing.T) {
	code, body, covers := uploadCover(t, "file", pngBytes)
	if code != http.StatusOK || body["cover_url"] != "http://localhost:9000/serpinedu-media/covers/k.png" {
		t.Errorf("status %d, body %v", code, body)
	}
	if !bytes.Equal(covers.got, pngBytes) {
		t.Errorf("use case got %v", covers.got)
	}
}

func TestFRAUT02_CoverLargerThanFiveMegabytesIs413(t *testing.T) {
	big := append(append([]byte{}, pngBytes...), make([]byte, domain.MaxCoverBytes)...)
	code, body, _ := uploadCover(t, "file", big)
	if code != http.StatusRequestEntityTooLarge || body["error"].(map[string]any)["code"] != "file_too_large" {
		t.Errorf("status %d, body %v", code, body)
	}
}

func TestFRAUT02_CoverOfAnotherTypeIs415(t *testing.T) {
	code, body, _ := uploadCover(t, "file", []byte("GIF89a......"))
	if code != http.StatusUnsupportedMediaType || body["error"].(map[string]any)["code"] != "unsupported_media_type" {
		t.Errorf("status %d, body %v", code, body)
	}
}

func TestUploadCoverWithoutTheFileFieldIs400(t *testing.T) {
	code, body, _ := uploadCover(t, "", nil)
	e := body["error"].(map[string]any)
	details, _ := e["details"].([]any)
	if code != http.StatusBadRequest || len(details) != 1 || details[0].(map[string]any)["field"] != "file" {
		t.Errorf("status %d, body %v", code, body)
	}
}
