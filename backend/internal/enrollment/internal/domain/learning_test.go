package domain

import (
	"errors"
	"slices"
	"testing"
)

func TestFRLRN12_CheckPage(t *testing.T) {
	cases := []struct {
		page, size int
		fields     []string
	}{
		{1, 1, nil},
		{3, MaxPageSize, nil},
		{0, 20, []string{"page"}},
		{1, 0, []string{"page_size"}},
		{1, MaxPageSize + 1, []string{"page_size"}},
		{-1, -1, []string{"page", "page_size"}},
	}
	for _, c := range cases {
		err := CheckPage(c.page, c.size)
		var out ErrPageOutOfRange
		if c.fields == nil {
			if err != nil {
				t.Errorf("CheckPage(%d, %d) = %v, want nil", c.page, c.size, err)
			}
			continue
		}
		if !errors.As(err, &out) || !slices.Equal(out.Fields, c.fields) {
			t.Errorf("CheckPage(%d, %d) = %v, want fields %v", c.page, c.size, err, c.fields)
		}
	}
}
