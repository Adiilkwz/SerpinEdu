package domain

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Field codes, the same as in the API contract.
const (
	CodeRequired             = "required"
	CodeTooShort             = "too_short"
	CodeTooLong              = "too_long"
	CodeInvalidFormat        = "invalid_format"
	CodeInvalidValue         = "invalid_value"
	CodeOutOfRange           = "out_of_range"
	CodeUnsupportedVideoHost = "unsupported_video_host"
)

// Limits of the fields, the same as in the API contract and the migrations.
const (
	MaxTitleLength          = 150
	MaxDescriptionLength    = 5000
	MaxTargetAudienceLength = 100
	MaxVideoURLLength       = 500
	MaxTextContentLength    = 50000
)

// FieldError is a problem with one field of a request.
type FieldError struct {
	Field string
	Code  string
}

// ValidationError lists the invalid fields of a request.
type ValidationError struct {
	Fields []FieldError
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("invalid fields: %v", e.Fields)
}

// Problems collects field errors while a request is checked.
type Problems []FieldError

// Add records a problem with a field.
func (p *Problems) Add(field, code string) {
	*p = append(*p, FieldError{Field: field, Code: code})
}

// Err returns a *ValidationError if there are problems, otherwise nil.
func (p Problems) Err() error {
	if len(p) == 0 {
		return nil
	}
	return &ValidationError{Fields: p}
}

// CheckTitle trims a title of a course, a module or a lesson and checks it.
func CheckTitle(p *Problems, field, title string) string {
	title = strings.TrimSpace(title)
	switch {
	case title == "":
		p.Add(field, CodeRequired)
	case utf8.RuneCountInString(title) > MaxTitleLength:
		p.Add(field, CodeTooLong)
	}
	return title
}

// CheckDescription trims a description; an empty description is stored as no description.
func CheckDescription(p *Problems, description *string) *string {
	if description == nil {
		return nil
	}
	d := strings.TrimSpace(*description)
	if d == "" {
		return nil
	}
	if utf8.RuneCountInString(d) > MaxDescriptionLength {
		p.Add("description", CodeTooLong)
	}
	return &d
}

// CheckTargetAudience trims the target audience (FR-AUT-02) and checks its length.
func CheckTargetAudience(p *Problems, audience *string) *string {
	if audience == nil {
		return nil
	}
	a := strings.TrimSpace(*audience)
	switch {
	case a == "":
		p.Add("target_audience", CodeTooShort)
	case utf8.RuneCountInString(a) > MaxTargetAudienceLength:
		p.Add("target_audience", CodeTooLong)
	}
	return &a
}

// CheckLevel checks the level of a course.
func CheckLevel(p *Problems, level *string) {
	if level != nil && *level != "beginner" && *level != "intermediate" && *level != "advanced" {
		p.Add("level", CodeInvalidValue)
	}
}

// CheckLanguage checks the language in which a course is taught.
func CheckLanguage(p *Problems, language *string) {
	if language != nil && *language != "en" && *language != "ru" {
		p.Add("language", CodeInvalidValue)
	}
}

// CheckPrice checks a price: a non-negative amount in USD (FR-AUT-02).
func CheckPrice(p *Problems, price *Price) {
	if price == nil {
		return
	}
	if price.AmountCents < 0 {
		p.Add("price.amount", CodeOutOfRange)
	}
	if price.Currency != "USD" {
		p.Add("price.currency", CodeInvalidValue)
	}
}

// videoHosts are the sites whose links a video lesson accepts (FR-AUT-04, ADR-0004):
// the YouTube and Vimeo addresses of a video page, a short link and an embedded player.
var videoHosts = map[string]bool{
	"youtube.com":              true,
	"www.youtube.com":          true,
	"m.youtube.com":            true,
	"youtu.be":                 true,
	"youtube-nocookie.com":     true,
	"www.youtube-nocookie.com": true,
	"vimeo.com":                true,
	"www.vimeo.com":            true,
	"player.vimeo.com":         true,
}

// CheckVideoURL checks the link of a video lesson. A link that is not a web address gives
// invalid_format; a web address of another site gives unsupported_video_host.
func CheckVideoURL(p *Problems, raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		p.Add("video_url", CodeRequired)
		return raw
	}
	if utf8.RuneCountInString(raw) > MaxVideoURLLength {
		p.Add("video_url", CodeTooLong)
		return raw
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || u.User != nil {
		p.Add("video_url", CodeInvalidFormat)
		return raw
	}
	if !videoHosts[strings.ToLower(u.Host)] {
		// u.Host includes a port, so a link with a port is not accepted either.
		p.Add("video_url", CodeUnsupportedVideoHost)
	}
	return raw
}

// markdownImage finds images in Markdown or HTML: ![alt](src) and <img ...>.
var markdownImage = regexp.MustCompile(`(?i)!\[[^\]]*\]\s*[\(\[]|<img\b`)

// CheckTextContent checks the text of a text lesson: Markdown without images (FR-AUT-04).
func CheckTextContent(p *Problems, text string) string {
	switch {
	case strings.TrimSpace(text) == "":
		p.Add("text_content", CodeRequired)
	case utf8.RuneCountInString(text) > MaxTextContentLength:
		p.Add("text_content", CodeTooLong)
	case markdownImage.MatchString(text):
		p.Add("text_content", CodeInvalidValue)
	}
	return text
}

// CheckLessonType checks the type of a new lesson.
func CheckLessonType(p *Problems, lessonType string) {
	if lessonType != LessonVideo && lessonType != LessonText && lessonType != LessonTest {
		p.Add("type", CodeInvalidValue)
	}
}
