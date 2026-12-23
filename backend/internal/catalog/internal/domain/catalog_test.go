package domain

import (
	"strings"
	"testing"
)

func TestFRCAT02_SearchTrimsKeywords(t *testing.T) {
	s, problems := NewSearch("  python  ", 2, 10)
	if problems != nil {
		t.Fatalf("problems %v, want none", problems)
	}
	if s != (Search{Query: "python", Page: 2, PageSize: 10}) {
		t.Errorf("got %+v", s)
	}
	if s.Offset() != 10 {
		t.Errorf("offset %d, want 10", s.Offset())
	}
}

func TestFRCAT02_SearchQueryLengthCountsCharacters(t *testing.T) {
	// 100 Cyrillic letters are 200 bytes but within the limit of 100 characters.
	if _, problems := NewSearch(strings.Repeat("я", MaxQueryLength), 1, 20); problems != nil {
		t.Errorf("100 characters: problems %v, want none", problems)
	}
	_, problems := NewSearch(strings.Repeat("a", MaxQueryLength+1), 1, 20)
	if problems["q"] != ProblemTooLong {
		t.Errorf("101 characters: problems %v, want q too long", problems)
	}
}

func TestFRCAT01_SearchPageLimits(t *testing.T) {
	cases := []struct {
		name           string
		page, pageSize int
		field          string
	}{
		{"page 0", 0, 20, "page"},
		{"page size 0", 1, 0, "page_size"},
		{"page size 101", 1, 101, "page_size"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, problems := NewSearch("", c.page, c.pageSize)
			if problems[c.field] != ProblemOutOfRange || len(problems) != 1 {
				t.Errorf("problems %v, want only %s out of range", problems, c.field)
			}
		})
	}
	if _, problems := NewSearch("", 1, MaxPageSize); problems != nil {
		t.Errorf("page size %d: problems %v, want none", MaxPageSize, problems)
	}
}
