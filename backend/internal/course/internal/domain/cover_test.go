package domain

import (
	"bytes"
	"testing"
)

var (
	jpegHeader = []byte{0xFF, 0xD8, 0xFF, 0xE0, 0, 0x10, 'J', 'F', 'I', 'F'}
	pngHeader  = []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1A, '\n', 0, 0, 0, 0x0D}
)

func TestFRAUT02_CoverIsJPEGOrPNG(t *testing.T) {
	cases := []struct {
		name     string
		data     []byte
		wantType string
		wantExt  string
		wantErr  error
	}{
		{"jpeg", jpegHeader, "image/jpeg", ".jpg", nil},
		{"png", pngHeader, "image/png", ".png", nil},
		{"gif", []byte("GIF89a......"), "", "", ErrUnsupportedMedia},
		{"pdf named cover.png", []byte("%PDF-1.7 ..."), "", "", ErrUnsupportedMedia},
		{"empty", nil, "", "", ErrCoverFileMissing},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			typ, ext, err := CheckCover(c.data)
			if typ != c.wantType || ext != c.wantExt || err != c.wantErr {
				t.Errorf("got %q %q %v, want %q %q %v", typ, ext, err, c.wantType, c.wantExt, c.wantErr)
			}
		})
	}
}

func TestFRAUT02_CoverIsAtMostFiveMegabytes(t *testing.T) {
	exact := append(append([]byte{}, pngHeader...), bytes.Repeat([]byte{0}, MaxCoverBytes-len(pngHeader))...)
	if _, _, err := CheckCover(exact); err != nil {
		t.Errorf("5,242,880 bytes: %v, want nil", err)
	}
	if _, _, err := CheckCover(append(exact, 0)); err != ErrFileTooLarge {
		t.Errorf("5,242,881 bytes: %v, want ErrFileTooLarge", err)
	}
}
