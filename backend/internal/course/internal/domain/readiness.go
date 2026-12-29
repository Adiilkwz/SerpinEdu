package domain

import "fmt"

// NotReadyError lists what a course is missing before it can be submitted for moderation
// (FR-AUT-07). The fields use the names of AuthorCourse in the API contract.
type NotReadyError struct {
	Fields []FieldError
}

func (e *NotReadyError) Error() string {
	return fmt.Sprintf("course not ready: %v", e.Fields)
}

// CheckReadiness returns a *NotReadyError if the course cannot be submitted: it needs a
// description, a level, a language, a target audience, a price and a cover (FR-AUT-02), at
// least one module, and at least one lesson in every module. The title and the category
// are always set. The check of tests comes with tests (FR-AUT-05).
func CheckReadiness(c Course) error {
	var p Problems
	if c.Description == nil {
		p.Add("description", CodeRequired)
	}
	if c.Level == nil {
		p.Add("level", CodeRequired)
	}
	if c.Language == nil {
		p.Add("language", CodeRequired)
	}
	if c.TargetAudience == nil {
		p.Add("target_audience", CodeRequired)
	}
	if c.Price == nil {
		p.Add("price", CodeRequired)
	}
	if c.CoverObjectKey == "" {
		p.Add("cover", CodeRequired)
	}
	if len(c.Modules) == 0 {
		p.Add("modules", CodeRequired)
	}
	for i, m := range c.Modules {
		if len(m.Lessons) == 0 {
			p.Add(fmt.Sprintf("modules[%d].lessons", i), CodeRequired)
		}
	}
	if len(p) == 0 {
		return nil
	}
	return &NotReadyError{Fields: p}
}
