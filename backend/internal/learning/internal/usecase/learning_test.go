package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/learning/internal/domain"
)

type fakeTx struct{ inTx bool }

func (f *fakeTx) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	f.inTx = true
	defer func() { f.inTx = false }()
	return fn(ctx)
}

type fakeCourses struct{ info LessonInfo }

func (f fakeCourses) LessonContext(context.Context, string) (LessonInfo, error) { return f.info, nil }

type fakeEnrollments bool

func (f fakeEnrollments) IsEnrolled(context.Context, string, string) (bool, error) {
	return bool(f), nil
}

type fakeRepo struct{ done map[string]bool }

func (f *fakeRepo) Complete(_ context.Context, _, lessonID string) (domain.Completion, error) {
	first := !f.done[lessonID]
	f.done[lessonID] = true
	return domain.Completion{LessonID: lessonID, First: first, CompletedAt: time.Unix(0, 0)}, nil
}
func (f *fakeRepo) IsCompleted(_ context.Context, _, lessonID string) (bool, error) {
	return f.done[lessonID], nil
}
func (f *fakeRepo) CountCompleted(_ context.Context, _ string, ids []string) (int, error) {
	n := 0
	for _, id := range ids {
		if f.done[id] {
			n++
		}
	}
	return n, nil
}

// fakeGamification records the calls and checks that they run in the transaction.
type fakeGamification struct {
	tx    *fakeTx
	calls []bool
	inTx  []bool
}

func (f *fakeGamification) LessonCompleted(_ context.Context, _, _ string, first bool, _ time.Time) (domain.Gamification, error) {
	f.calls = append(f.calls, first)
	f.inTx = append(f.inTx, f.tx.inTx)
	xp := 0
	if first {
		xp = 10
	}
	return domain.Gamification{XPAwarded: xp, Level: 1}, nil
}

func newLearning(enrolled bool, lessonType string) (*Learning, *fakeGamification) {
	tx := &fakeTx{}
	g := &fakeGamification{tx: tx}
	info := LessonInfo{ID: "l1", CourseID: "c1", Type: lessonType, LessonIDs: []string{"l1", "l2", "l3"}}
	return New(tx, fakeCourses{info}, fakeEnrollments(enrolled), &fakeRepo{done: map[string]bool{}}, g), g
}

func TestFRGAM02_GamificationLearnsWhetherTheCompletionIsTheFirst(t *testing.T) {
	l, g := newLearning(true, "text")
	for range 2 {
		res, err := l.Complete(context.Background(), "s1", "l1")
		if err != nil {
			t.Fatalf("Complete: %v", err)
		}
		if res.Progress != (domain.Progress{Completed: 1, Total: 3}) {
			t.Errorf("progress %+v, want 1 of 3", res.Progress)
		}
	}
	if len(g.calls) != 2 || !g.calls[0] || g.calls[1] {
		t.Errorf("first flags %v, want [true false]", g.calls)
	}
	if !g.inTx[0] || !g.inTx[1] {
		t.Errorf("gamification ran outside the transaction: %v", g.inTx)
	}
}

func TestFRLRN05_NothingIsAwardedWithoutACompletion(t *testing.T) {
	for name, tc := range map[string]struct {
		enrolled   bool
		lessonType string
		want       error
	}{
		"not enrolled": {false, "text", domain.ErrNotEnrolled},
		"test lesson":  {true, "test", domain.ErrNotCompletable},
	} {
		l, g := newLearning(tc.enrolled, tc.lessonType)
		if _, err := l.Complete(context.Background(), "s1", "l1"); !errors.Is(err, tc.want) {
			t.Errorf("%s: got %v, want %v", name, err, tc.want)
		}
		if len(g.calls) != 0 {
			t.Errorf("%s: gamification was called", name)
		}
	}
}
