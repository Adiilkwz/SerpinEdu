package domain

import "time"

// Paging of "My learning" (FR-LRN-12), the same as in the catalog.
const (
	DefaultPage     = 1
	DefaultPageSize = 20
	MaxPageSize     = 100
)

// ErrPageOutOfRange is returned for a page below 1 or a page size outside 1…MaxPageSize.
type ErrPageOutOfRange struct {
	Fields []string // "page", "page_size", in the order of the contract
}

func (e ErrPageOutOfRange) Error() string { return "page out of range" }

// CheckPage returns ErrPageOutOfRange for a page or a page size out of range, or nil.
func CheckPage(page, pageSize int) error {
	var fields []string
	if page < 1 {
		fields = append(fields, "page")
	}
	if pageSize < 1 || pageSize > MaxPageSize {
		fields = append(fields, "page_size")
	}
	if len(fields) > 0 {
		return ErrPageOutOfRange{Fields: fields}
	}
	return nil
}

// CourseCard is a course as the catalog lists it (CourseSummary in the contract).
type CourseCard struct {
	ID             string
	Title          string
	AuthorID       string
	AuthorName     string
	CategorySlug   string
	Level          string
	Language       string
	PriceCents     int
	Currency       string
	CoverObjectKey string // empty if the course has no cover
	StudentsCount  int
}

// Progress is how many lessons of a course a student has completed (FR-LRN-07).
type Progress struct {
	Completed int
	Total     int
	Percent   int
}

// MyEnrollment is a course of the student in "My learning" (FR-LRN-12).
type MyEnrollment struct {
	Course     CourseCard
	EnrolledAt time.Time
	Progress   Progress
}

// MyEnrollmentPage is one page of "My learning"; Total counts all enrolments.
type MyEnrollmentPage struct {
	Items    []MyEnrollment
	Page     int
	PageSize int
	Total    int
}
