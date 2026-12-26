package domain

import "fmt"

// Optional is a field of a change request: Set tells whether the field was sent, and a nil
// Value with Set means the field is cleared.
type Optional[T any] struct {
	Set   bool
	Value *T
}

// CourseChange is a change of the course fields; only the fields that are set change
// (FR-AUT-02). The title and the category cannot be cleared.
type CourseChange struct {
	Title          Optional[string]
	Category       Optional[string] // category slug
	Description    Optional[string]
	Level          Optional[string]
	Language       Optional[string]
	TargetAudience Optional[string]
	Price          Optional[Price]
}

// Empty reports whether the change has no fields.
func (c CourseChange) Empty() bool {
	return !c.Title.Set && !c.Category.Set && !c.Description.Set && !c.Level.Set &&
		!c.Language.Set && !c.TargetAudience.Set && !c.Price.Set
}

// NewCourseFields checks the fields of a new course. The category is resolved by the use
// case, so only its presence is checked here.
func NewCourseFields(title string, category string, description, level, language, audience *string,
	price *Price) (CourseFields, Problems) {
	var p Problems
	f := CourseFields{Title: CheckTitle(&p, "title", title)}
	if category == "" {
		p.Add("category", CodeRequired)
	}
	f.Description = CheckDescription(&p, description)
	CheckLevel(&p, level)
	f.Level = level
	CheckLanguage(&p, language)
	f.Language = language
	f.TargetAudience = CheckTargetAudience(&p, audience)
	CheckPrice(&p, price)
	f.Price = price
	return f, p
}

// Apply returns the fields after the change. The category is resolved by the use case.
func (c CourseChange) Apply(f CourseFields) (CourseFields, Problems) {
	var p Problems
	if c.Title.Set {
		if c.Title.Value == nil {
			p.Add("title", CodeRequired)
		} else {
			f.Title = CheckTitle(&p, "title", *c.Title.Value)
		}
	}
	if c.Category.Set && (c.Category.Value == nil || *c.Category.Value == "") {
		p.Add("category", CodeRequired)
	}
	if c.Description.Set {
		f.Description = CheckDescription(&p, c.Description.Value)
	}
	if c.Level.Set {
		CheckLevel(&p, c.Level.Value)
		f.Level = c.Level.Value
	}
	if c.Language.Set {
		CheckLanguage(&p, c.Language.Value)
		f.Language = c.Language.Value
	}
	if c.TargetAudience.Set {
		f.TargetAudience = CheckTargetAudience(&p, c.TargetAudience.Value)
	}
	if c.Price.Set {
		CheckPrice(&p, c.Price.Value)
		f.Price = c.Price.Value
	}
	return f, p
}

// NewLesson checks a new lesson (FR-AUT-04): a video lesson needs a YouTube or Vimeo link,
// a text lesson needs text, a test lesson has neither.
func NewLesson(title, lessonType string, videoURL, textContent *string) (Lesson, error) {
	var p Problems
	l := Lesson{Title: CheckTitle(&p, "title", title), Type: lessonType}
	CheckLessonType(&p, lessonType)
	switch lessonType {
	case LessonVideo:
		u := CheckVideoURL(&p, deref(videoURL))
		l.VideoURL = &u
		if textContent != nil {
			p.Add("text_content", CodeInvalidValue)
		}
	case LessonText:
		t := CheckTextContent(&p, deref(textContent))
		l.TextContent = &t
		if videoURL != nil {
			p.Add("video_url", CodeInvalidValue)
		}
	case LessonTest:
		if videoURL != nil {
			p.Add("video_url", CodeInvalidValue)
		}
		if textContent != nil {
			p.Add("text_content", CodeInvalidValue)
		}
	}
	return l, p.Err()
}

// LessonChange is a change of a lesson; nil fields are not changed.
type LessonChange struct {
	Title       *string
	Type        *string
	VideoURL    *string
	TextContent *string
}

// Empty reports whether the change has no fields.
func (c LessonChange) Empty() bool {
	return c.Title == nil && c.Type == nil && c.VideoURL == nil && c.TextContent == nil
}

// Apply returns the lesson after the change. The type can change only between video and
// text, and the field of the new type must be sent with it; the field of the old type is
// then removed (FR-AUT-04).
func (c LessonChange) Apply(l Lesson) (Lesson, error) {
	var p Problems
	if c.Title != nil {
		l.Title = CheckTitle(&p, "title", *c.Title)
	}
	newType := l.Type
	if c.Type != nil {
		if (*c.Type != LessonVideo && *c.Type != LessonText) || l.Type == LessonTest {
			p.Add("type", CodeInvalidValue)
			return l, p.Err()
		}
		newType = *c.Type
	}
	switching := newType != l.Type

	switch newType {
	case LessonVideo:
		if c.VideoURL != nil {
			u := CheckVideoURL(&p, *c.VideoURL)
			l.VideoURL = &u
		} else if switching {
			p.Add("video_url", CodeRequired)
		}
		if c.TextContent != nil {
			p.Add("text_content", CodeInvalidValue)
		}
		l.TextContent = nil
	case LessonText:
		if c.TextContent != nil {
			t := CheckTextContent(&p, *c.TextContent)
			l.TextContent = &t
		} else if switching {
			p.Add("text_content", CodeRequired)
		}
		if c.VideoURL != nil {
			p.Add("video_url", CodeInvalidValue)
		}
		l.VideoURL = nil
	case LessonTest:
		if c.VideoURL != nil {
			p.Add("video_url", CodeInvalidValue)
		}
		if c.TextContent != nil {
			p.Add("text_content", CodeInvalidValue)
		}
	}
	l.Type = newType
	return l, p.Err()
}

// CheckStructure checks that the new order lists every module and every lesson of the
// course exactly once (FR-AUT-03). A lesson may move to another module.
func CheckStructure(c Course, s Structure) error {
	modules := map[string]bool{}
	lessons := map[string]bool{}
	for _, m := range c.Modules {
		modules[m.ID] = true
		for _, l := range m.Lessons {
			lessons[l.ID] = true
		}
	}
	var p Problems
	seenModules := map[string]bool{}
	seenLessons := map[string]bool{}
	for i, m := range s {
		if !modules[m.ID] || seenModules[m.ID] {
			p.Add(fmt.Sprintf("modules[%d].id", i), CodeInvalidValue)
		}
		seenModules[m.ID] = true
		for j, id := range m.LessonIDs {
			if !lessons[id] || seenLessons[id] {
				p.Add(fmt.Sprintf("modules[%d].lesson_ids[%d]", i, j), CodeInvalidValue)
			}
			seenLessons[id] = true
		}
	}
	if len(p) == 0 && (len(seenModules) != len(modules) || len(seenLessons) != len(lessons)) {
		// Every listed item is valid, so something is missing.
		p.Add("modules", CodeInvalidValue)
	}
	return p.Err()
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
