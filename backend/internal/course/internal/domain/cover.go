package domain

import (
	"bytes"
	"errors"
)

// MaxCoverBytes is the largest cover image: 5 MB (FR-AUT-02, API contract).
const MaxCoverBytes = 5 * 1024 * 1024

// CoverPrefix is the folder of the covers in the object storage; anyone may read it
// (ADR-0011).
const CoverPrefix = "covers/"

// Errors of a cover upload.
var (
	ErrFileTooLarge     = errors.New("file too large")
	ErrUnsupportedMedia = errors.New("unsupported media type")
	ErrCoverFileMissing = errors.New("cover file missing")
)

// CoverType returns the content type and the file extension of a cover image. Only JPEG
// and PNG are accepted; the type is taken from the first bytes of the file, not from its
// name or from what the browser says.
func CoverType(data []byte) (contentType, extension string, err error) {
	switch {
	case bytes.HasPrefix(data, []byte{0xFF, 0xD8, 0xFF}):
		return "image/jpeg", ".jpg", nil
	case bytes.HasPrefix(data, []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1A, '\n'}):
		return "image/png", ".png", nil
	default:
		return "", "", ErrUnsupportedMedia
	}
}

// CheckCover checks the size and the type of a cover image.
func CheckCover(data []byte) (contentType, extension string, err error) {
	if len(data) == 0 {
		return "", "", ErrCoverFileMissing
	}
	if len(data) > MaxCoverBytes {
		return "", "", ErrFileTooLarge
	}
	return CoverType(data)
}
