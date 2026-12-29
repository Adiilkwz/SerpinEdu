package domain

import (
	"reflect"
	"strings"
	"testing"
)

func codeOf(p Problems, field string) string {
	for _, f := range p {
		if f.Field == field {
			return f.Code
		}
	}
	return ""
}

func TestFRAUT04_VideoLinkAcceptsOnlyYouTubeAndVimeo(t *testing.T) {
	cases := map[string]string{
		"https://www.youtube.com/watch?v=dQw4w9WgXcQ":        "",
		"https://youtube.com/watch?v=dQw4w9WgXcQ":            "",
		"https://m.youtube.com/watch?v=dQw4w9WgXcQ":          "",
		"https://youtu.be/dQw4w9WgXcQ":                       "",
		"https://www.youtube.com/embed/dQw4w9WgXcQ":          "",
		"https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ": "",
		"https://WWW.YouTube.com/watch?v=dQw4w9WgXcQ":        "",
		"http://www.youtube.com/watch?v=dQw4w9WgXcQ":         "",
		"https://vimeo.com/76979871":                         "",
		"https://player.vimeo.com/video/76979871":            "",
		"  https://vimeo.com/76979871  ":                     "",
		"https://rutube.ru/video/abc/":                       CodeUnsupportedVideoHost,
		"https://youtube.com.evil.example/watch?v=x":         CodeUnsupportedVideoHost,
		"https://evilyoutube.com/watch?v=x":                  CodeUnsupportedVideoHost,
		"https://www.youtube.com:8443/watch?v=x":             CodeUnsupportedVideoHost,
		"https://storage.example.com/video.mp4":              CodeUnsupportedVideoHost,
		"ftp://www.youtube.com/watch?v=x":                    CodeInvalidFormat,
		"javascript:alert(1)":                                CodeInvalidFormat,
		"www.youtube.com/watch?v=x":                          CodeInvalidFormat,
		"https://user:pass@www.youtube.com/watch?v=x":        CodeInvalidFormat,
		"": CodeRequired,
		"https://www.youtube.com/watch?v=" + strings.Repeat("a", MaxVideoURLLength): CodeTooLong,
	}
	for link, want := range cases {
		var p Problems
		CheckVideoURL(&p, link)
		if got := codeOf(p, "video_url"); got != want {
			t.Errorf("%q: code %q, want %q", link, got, want)
		}
	}
}

func TestFRAUT04_TextLessonIsMarkdownWithoutImages(t *testing.T) {
	cases := map[string]string{
		"A NumPy array stores values of one type. Create one with `np.array([1, 2, 3])`.": "",
		"See [the docs](https://numpy.org) and **bold** text.":                            "",
		"Look: ![diagram](https://example.com/a.png)":                                     CodeInvalidValue,
		"Look: ![diagram][ref]":                                                           CodeInvalidValue,
		`<IMG src="a.png">`:                                                               CodeInvalidValue,
		"   ":                                                                             CodeRequired,
		strings.Repeat("я", MaxTextContentLength+1):                                       CodeTooLong,
	}
	for text, want := range cases {
		var p Problems
		CheckTextContent(&p, text)
		if got := codeOf(p, "text_content"); got != want {
			t.Errorf("%.40q: code %q, want %q", text, got, want)
		}
	}
}

func TestFRAUT02_CourseNeedsTitleAndCategory(t *testing.T) {
	_, p := NewCourseFields("  ", "", nil, nil, nil, nil, nil)
	want := Problems{{"title", CodeRequired}, {"category", CodeRequired}}
	if !reflect.DeepEqual(p, want) {
		t.Errorf("problems %v, want %v", p, want)
	}
}

func TestFRAUT02_CourseFieldsAreChecked(t *testing.T) {
	level, lang, audience := "expert", "kk", ""
	_, p := NewCourseFields(strings.Repeat("a", MaxTitleLength+1), "data", nil, &level, &lang, &audience,
		&Price{AmountCents: -1, Currency: "EUR"})
	want := Problems{
		{"title", CodeTooLong}, {"level", CodeInvalidValue}, {"language", CodeInvalidValue},
		{"target_audience", CodeTooShort}, {"price.amount", CodeOutOfRange}, {"price.currency", CodeInvalidValue},
	}
	if !reflect.DeepEqual(p, want) {
		t.Errorf("problems %v, want %v", p, want)
	}
}

func TestFRAUT02_FreeCourseHasPriceZero(t *testing.T) {
	f, p := NewCourseFields("Python", "programming", nil, nil, nil, nil, &Price{AmountCents: 0, Currency: "USD"})
	if p != nil || f.Price == nil || f.Price.AmountCents != 0 {
		t.Errorf("fields %+v, problems %v", f, p)
	}
}

func TestFRAUT02_ChangeKeepsUnsentFieldsAndClearsNull(t *testing.T) {
	desc, level := "Old", "beginner"
	f := CourseFields{Title: "T", CategoryID: "c", Description: &desc, Level: &level}
	newTitle := " New title "
	got, p := CourseChange{
		Title:       Optional[string]{Set: true, Value: &newTitle},
		Description: Optional[string]{Set: true}, // null clears the description
	}.Apply(f)
	if p != nil {
		t.Fatalf("problems %v", p)
	}
	if got.Title != "New title" || got.Description != nil || got.Level == nil || *got.Level != "beginner" {
		t.Errorf("got %+v", got)
	}
}

func TestFRAUT02_TitleAndCategoryCannotBeCleared(t *testing.T) {
	_, p := CourseChange{Title: Optional[string]{Set: true}, Category: Optional[string]{Set: true}}.
		Apply(CourseFields{Title: "T", CategoryID: "c"})
	want := Problems{{"title", CodeRequired}, {"category", CodeRequired}}
	if !reflect.DeepEqual(p, want) {
		t.Errorf("problems %v, want %v", p, want)
	}
}

func TestFRAUT07_OnlyDraftAndRejectedCoursesAreEditable(t *testing.T) {
	want := map[string]bool{StatusDraft: true, StatusRejected: true, StatusPendingReview: false, StatusPublished: false}
	for status, editable := range want {
		if Editable(status) != editable {
			t.Errorf("Editable(%s) = %v, want %v", status, !editable, editable)
		}
	}
}

func TestNFRSEC03_OnlyTheAuthorHasAccess(t *testing.T) {
	h := CourseHeader{ID: "c", AuthorID: "a", Status: StatusPublished}
	if err := h.CheckAuthorAccess("other", false); err != ErrForbidden {
		t.Errorf("other author: %v, want ErrForbidden", err)
	}
	if err := h.CheckAuthorAccess("a", false); err != nil {
		t.Errorf("author reads a published course: %v, want nil", err)
	}
	if err := h.CheckAuthorAccess("a", true); err != ErrNotEditable {
		t.Errorf("author changes a published course: %v, want ErrNotEditable", err)
	}
}
