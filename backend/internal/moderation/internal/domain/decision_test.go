package domain

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func ptr(s string) *string { return &s }

func fieldsOf(t *testing.T, err error) []FieldError {
	t.Helper()
	var v *ValidationError
	if !errors.As(err, &v) {
		t.Fatalf("got %v, want *ValidationError", err)
	}
	return v.Fields
}

func TestFRADM01_ApproveNeedsNoComment(t *testing.T) {
	d, err := NewDecision(DecisionApprove, nil)
	if err != nil || !d.Approve || d.Comment != "" || d.Stored() != "approved" {
		t.Errorf("got %+v, %v; want an approval without a comment", d, err)
	}
}

func TestFRADM01_RejectNeedsAComment(t *testing.T) {
	for name, comment := range map[string]*string{"absent": nil, "empty": ptr(""), "only spaces": ptr("  \n ")} {
		t.Run(name, func(t *testing.T) {
			_, err := NewDecision(DecisionReject, comment)
			if got := fieldsOf(t, err); !reflect.DeepEqual(got, []FieldError{{"comment", CodeRequired}}) {
				t.Errorf("got %v, want comment required", got)
			}
		})
	}
}

func TestFRADM01_RejectKeepsTheTrimmedComment(t *testing.T) {
	d, err := NewDecision(DecisionReject, ptr("  Add a cover.  "))
	if err != nil || d.Approve || d.Comment != "Add a cover." || d.Stored() != "rejected" {
		t.Errorf("got %+v, %v; want a rejection with the trimmed comment", d, err)
	}
}

func TestFRADM01_CommentLimitIsCountedInCharacters(t *testing.T) {
	if _, err := NewDecision(DecisionReject, ptr(strings.Repeat("я", MaxCommentLength))); err != nil {
		t.Errorf("2000 characters: %v", err)
	}
	_, err := NewDecision(DecisionReject, ptr(strings.Repeat("я", MaxCommentLength+1)))
	if got := fieldsOf(t, err); !reflect.DeepEqual(got, []FieldError{{"comment", CodeTooLong}}) {
		t.Errorf("got %v, want comment too_long", got)
	}
}

func TestFRADM01_DecisionMustBeKnown(t *testing.T) {
	for decision, code := range map[string]string{"": CodeRequired, "publish": CodeInvalidValue} {
		_, err := NewDecision(decision, ptr("x"))
		if got := fieldsOf(t, err); !reflect.DeepEqual(got, []FieldError{{"decision", code}}) {
			t.Errorf("%q: got %v, want decision %s", decision, got, code)
		}
	}
}

func TestQueueChecksItsParameters(t *testing.T) {
	q, err := NewQueue("", DefaultPage, DefaultPageSize)
	if err != nil || q.Offset() != 0 {
		t.Errorf("defaults: %+v, %v", q, err)
	}
	if q, _ := NewQueue(StatusPendingReview, 3, 10); q.Offset() != 20 {
		t.Errorf("offset %d, want 20", q.Offset())
	}
	_, err = NewQueue("published", 0, 101)
	want := []FieldError{{"status", CodeInvalidValue}, {"page", CodeOutOfRange}, {"page_size", CodeOutOfRange}}
	if got := fieldsOf(t, err); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
