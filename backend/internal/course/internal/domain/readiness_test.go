package domain

import (
	"errors"
	"reflect"
	"testing"
)

func readyCourse() Course {
	text := "text"
	level, language := "beginner", "en"
	return Course{
		CourseFields: CourseFields{
			Title: "Go", CategoryID: "c1", Description: &text, Level: &level, Language: &language,
			TargetAudience: &text, Price: &Price{AmountCents: 0, Currency: "USD"},
		},
		CoverObjectKey: "covers/a.png",
		Modules:        []Module{{ID: "m1", Lessons: []Lesson{{ID: "l1"}}}},
	}
}

func TestFRAUT07_CompleteCourseIsReady(t *testing.T) {
	if err := CheckReadiness(readyCourse()); err != nil {
		t.Errorf("CheckReadiness: %v", err)
	}
}

func TestFRAUT07_NotReadyListsEveryMissingItem(t *testing.T) {
	c := readyCourse()
	c.Description, c.Level, c.Language, c.TargetAudience, c.Price = nil, nil, nil, nil, nil
	c.CoverObjectKey = ""
	c.Modules = []Module{{ID: "m1", Lessons: []Lesson{{ID: "l1"}}}, {ID: "m2"}}

	var nr *NotReadyError
	if err := CheckReadiness(c); !errors.As(err, &nr) {
		t.Fatalf("got %v, want *NotReadyError", err)
	}
	want := []FieldError{
		{"description", CodeRequired}, {"level", CodeRequired}, {"language", CodeRequired},
		{"target_audience", CodeRequired}, {"price", CodeRequired}, {"cover", CodeRequired},
		{"modules[1].lessons", CodeRequired},
	}
	if !reflect.DeepEqual(nr.Fields, want) {
		t.Errorf("got %v, want %v", nr.Fields, want)
	}
}

func TestFRAUT07_CourseWithoutModulesIsNotReady(t *testing.T) {
	c := readyCourse()
	c.Modules = nil
	var nr *NotReadyError
	if err := CheckReadiness(c); !errors.As(err, &nr) || !reflect.DeepEqual(nr.Fields, []FieldError{{"modules", CodeRequired}}) {
		t.Errorf("got %v, want modules required", err)
	}
}
