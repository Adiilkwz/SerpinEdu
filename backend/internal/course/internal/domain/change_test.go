package domain

import (
	"errors"
	"reflect"
	"testing"
)

func fields(err error) []FieldError {
	var v *ValidationError
	if errors.As(err, &v) {
		return v.Fields
	}
	return nil
}

func ptr(s string) *string { return &s }

func TestFRAUT04_NewLessonFieldsFollowTheType(t *testing.T) {
	yt := "https://youtu.be/dQw4w9WgXcQ"
	cases := []struct {
		name        string
		lessonType  string
		video, text *string
		want        []FieldError
	}{
		{"video", LessonVideo, &yt, nil, nil},
		{"video without link", LessonVideo, nil, nil, []FieldError{{"video_url", CodeRequired}}},
		{"video with text", LessonVideo, &yt, ptr("x"), []FieldError{{"text_content", CodeInvalidValue}}},
		{"text", LessonText, nil, ptr("Hello"), nil},
		{"text with link", LessonText, &yt, ptr("Hello"), []FieldError{{"video_url", CodeInvalidValue}}},
		{"test", LessonTest, nil, nil, nil},
		{"test with text", LessonTest, nil, ptr("x"), []FieldError{{"text_content", CodeInvalidValue}}},
		{"unknown type", "quiz", nil, nil, []FieldError{{"type", CodeInvalidValue}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := NewLesson("Lesson", c.lessonType, c.video, c.text)
			if got := fields(err); !reflect.DeepEqual(got, c.want) {
				t.Errorf("fields %v, want %v", got, c.want)
			}
		})
	}
}

func TestFRAUT04_LessonTypeChangesOnlyBetweenVideoAndText(t *testing.T) {
	video := Lesson{ID: "l", Title: "L", Type: LessonVideo, VideoURL: ptr("https://vimeo.com/1")}

	got, err := LessonChange{Type: ptr(LessonText), TextContent: ptr("Now text")}.Apply(video)
	if err != nil || got.Type != LessonText || got.VideoURL != nil || *got.TextContent != "Now text" {
		t.Errorf("video → text: %+v, %v", got, err)
	}

	_, err = LessonChange{Type: ptr(LessonText)}.Apply(video)
	if f := fields(err); !reflect.DeepEqual(f, []FieldError{{"text_content", CodeRequired}}) {
		t.Errorf("video → text without text: %v", f)
	}

	_, err = LessonChange{Type: ptr(LessonTest)}.Apply(video)
	if f := fields(err); !reflect.DeepEqual(f, []FieldError{{"type", CodeInvalidValue}}) {
		t.Errorf("video → test: %v", f)
	}

	test := Lesson{ID: "t", Title: "T", Type: LessonTest}
	_, err = LessonChange{Type: ptr(LessonVideo), VideoURL: ptr("https://vimeo.com/1")}.Apply(test)
	if f := fields(err); !reflect.DeepEqual(f, []FieldError{{"type", CodeInvalidValue}}) {
		t.Errorf("test → video: %v", f)
	}

	_, err = LessonChange{TextContent: ptr("x")}.Apply(video)
	if f := fields(err); !reflect.DeepEqual(f, []FieldError{{"text_content", CodeInvalidValue}}) {
		t.Errorf("text for a video lesson: %v", f)
	}

	_, err = LessonChange{VideoURL: ptr("https://example.com/v.mp4")}.Apply(video)
	if f := fields(err); !reflect.DeepEqual(f, []FieldError{{"video_url", CodeUnsupportedVideoHost}}) {
		t.Errorf("other site: %v", f)
	}
}

func TestFRAUT03_StructureListsEveryItemOnce(t *testing.T) {
	course := Course{Modules: []Module{
		{ID: "m1", Lessons: []Lesson{{ID: "l1"}, {ID: "l2"}}},
		{ID: "m2", Lessons: []Lesson{{ID: "l3"}}},
	}}
	cases := []struct {
		name string
		s    Structure
		want []FieldError
	}{
		{"swap modules and move a lesson", Structure{{"m2", []string{"l3", "l1"}}, {"m1", []string{"l2"}}}, nil},
		{"missing lesson", Structure{{"m1", []string{"l1"}}, {"m2", []string{"l3"}}}, []FieldError{{"modules", CodeInvalidValue}}},
		{"missing module", Structure{{"m1", []string{"l1", "l2", "l3"}}}, []FieldError{{"modules", CodeInvalidValue}}},
		{"lesson twice", Structure{{"m1", []string{"l1", "l2"}}, {"m2", []string{"l3", "l1"}}},
			[]FieldError{{"modules[1].lesson_ids[1]", CodeInvalidValue}}},
		{"unknown module", Structure{{"m1", []string{"l1", "l2"}}, {"mX", []string{"l3"}}},
			[]FieldError{{"modules[1].id", CodeInvalidValue}}},
		{"lesson of another course", Structure{{"m1", []string{"l1", "l2", "lX"}}, {"m2", []string{"l3"}}},
			[]FieldError{{"modules[0].lesson_ids[2]", CodeInvalidValue}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := fields(CheckStructure(course, c.s)); !reflect.DeepEqual(got, c.want) {
				t.Errorf("fields %v, want %v", got, c.want)
			}
		})
	}
}
