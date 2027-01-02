package usecase

import (
	"context"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/course/internal/domain"
)

// LessonRef names a lesson next to another one.
type LessonRef struct {
	ID    string
	Title string
}

// LessonContext is a lesson with what learning needs around it (FR-LRN-03, FR-LRN-07):
// the course, its author and status, the lessons before and after it across module
// borders, and all lesson IDs of the course in their order.
type LessonContext struct {
	Lesson    domain.Lesson
	ModuleID  string
	CourseID  string
	AuthorID  string
	Status    string
	Previous  *LessonRef // nil for the first lesson of the course
	Next      *LessonRef // nil for the last lesson of the course
	LessonIDs []string
}

// LessonContext returns a lesson with its course; an unknown lesson gives
// domain.ErrNotFound.
func (p *Pages) LessonContext(ctx context.Context, lessonID string) (LessonContext, error) {
	courseID, err := p.repo.CourseOfLesson(ctx, lessonID)
	if err != nil {
		return LessonContext{}, err
	}
	course, err := p.repo.LoadCourse(ctx, courseID)
	if err != nil {
		return LessonContext{}, err
	}
	return lessonContext(course, lessonID)
}

// lessonContext finds the lesson in the course structure. The lessons of all modules are
// one sequence, so the next lesson after the last one of a module is the first one of the
// next module (FR-LRN-03).
func lessonContext(course domain.Course, lessonID string) (LessonContext, error) {
	type item struct {
		lesson   domain.Lesson
		moduleID string
	}
	var all []item
	for _, m := range course.Modules {
		for _, l := range m.Lessons {
			all = append(all, item{l, m.ID})
		}
	}
	out := LessonContext{CourseID: course.ID, AuthorID: course.AuthorID, Status: course.Status,
		LessonIDs: make([]string, 0, len(all))}
	found := -1
	for i, it := range all {
		out.LessonIDs = append(out.LessonIDs, it.lesson.ID)
		if it.lesson.ID == lessonID {
			found = i
		}
	}
	if found < 0 {
		// The lesson was moved or deleted between the two reads.
		return LessonContext{}, domain.ErrNotFound
	}
	out.Lesson, out.ModuleID = all[found].lesson, all[found].moduleID
	if found > 0 {
		prev := all[found-1].lesson
		out.Previous = &LessonRef{ID: prev.ID, Title: prev.Title}
	}
	if found < len(all)-1 {
		next := all[found+1].lesson
		out.Next = &LessonRef{ID: next.ID, Title: next.Title}
	}
	return out, nil
}
