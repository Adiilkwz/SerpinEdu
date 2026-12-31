package domain

import (
	"errors"
	"testing"
)

func TestFRLRN01_FreeCourseWithConfirmedEmail(t *testing.T) {
	if err := CheckEnrollment(true, 0); err != nil {
		t.Errorf("got %v, want nil", err)
	}
}

func TestFRACC02_UnconfirmedEmailCannotEnrol(t *testing.T) {
	// The email is checked first: a user with an unconfirmed email learns that, also for a
	// paid course.
	for _, price := range []int{0, 1999} {
		if err := CheckEnrollment(false, price); !errors.Is(err, ErrEmailNotConfirmed) {
			t.Errorf("price %d: got %v, want ErrEmailNotConfirmed", price, err)
		}
	}
}

func TestFRLRN01_PaidCourseNeedsPayment(t *testing.T) {
	if err := CheckEnrollment(true, 1); !errors.Is(err, ErrPaymentRequired) {
		t.Errorf("got %v, want ErrPaymentRequired", err)
	}
}
