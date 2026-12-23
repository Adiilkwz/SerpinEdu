// Package domain contains the entities and rules of the catalog: categories, the search
// in published courses and its paging (FR-CAT-01, FR-CAT-02). It imports only the standard
// library (ADR-0008).
package domain

import (
	"strings"
	"time"
	"unicode/utf8"
)

// Limits of a catalog search, the same as in the API contract.
const (
	MaxQueryLength  = 100
	DefaultPage     = 1
	DefaultPageSize = 20
	MaxPageSize     = 100
)

// Category is a course category with its name in English and Russian.
type Category struct {
	Slug   string
	NameEN string
	NameRU string
}

// Price is an amount in cents with its currency; an amount of 0 means a free course.
type Price struct {
	AmountCents int
	Currency    string
}

// CourseSummary is a published course as it is shown in the catalog.
type CourseSummary struct {
	ID             string
	Title          string
	AuthorID       string
	AuthorName     string
	CategorySlug   string
	Level          string
	Language       string
	Price          Price
	CoverObjectKey string // empty if the course has no cover
	StudentsCount  int
	PublishedAt    time.Time
}

// Search is a validated catalog search: keywords and the page to return.
type Search struct {
	Query    string // trimmed; empty means all published courses
	Page     int
	PageSize int
}

// Problems of a search request. The HTTP adapter turns them into field codes of the API.
type Problem int

const (
	ProblemNone Problem = iota
	ProblemTooLong
	ProblemOutOfRange
)

// NewSearch trims the keywords and checks the limits. Each returned problem belongs to one
// field: "q", "page" or "page_size".
func NewSearch(query string, page, pageSize int) (Search, map[string]Problem) {
	problems := map[string]Problem{}
	query = strings.TrimSpace(query)
	if utf8.RuneCountInString(query) > MaxQueryLength {
		problems["q"] = ProblemTooLong
	}
	if page < 1 {
		problems["page"] = ProblemOutOfRange
	}
	if pageSize < 1 || pageSize > MaxPageSize {
		problems["page_size"] = ProblemOutOfRange
	}
	if len(problems) > 0 {
		return Search{}, problems
	}
	return Search{Query: query, Page: page, PageSize: pageSize}, nil
}

// Offset is the number of courses before the requested page.
func (s Search) Offset() int {
	return (s.Page - 1) * s.PageSize
}

// CoursePage is one page of the search result; Total counts all matching courses.
type CoursePage struct {
	Items    []CourseSummary
	Page     int
	PageSize int
	Total    int
}
