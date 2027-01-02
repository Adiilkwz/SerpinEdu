package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/course/internal/domain"
)

// CoursePage is a course as its public page shows it (FR-CAT-05).
type CoursePage struct {
	domain.Course
	CategorySlug  string
	AuthorName    string
	StudentsCount int
	// Enrollment is set only for a user enrolled in the course (FR-LRN-05, FR-LRN-07).
	Enrollment *PageEnrollment
}

// PageEnrollment is the enrolment of the caller in the course and their progress.
type PageEnrollment struct {
	EnrolledAt         time.Time
	CompletedLessonIDs []string
	Total              int
	Percent            int
}

// Pages returns the public pages of courses. Everyone may open them (NFR-SEC-03: the
// route is open to guests).
type Pages struct {
	repo       Repository
	categories Categories
	users      Users
	students   Students    // may be nil; then the count is 0
	enrolled   Enrollments // may be nil; then the page has no enrolment
	progress   Progress
}

// PageDeps are the ports of the course page; Students, Enrollments and Progress may be nil.
type PageDeps struct {
	Categories  Categories
	Users       Users
	Students    Students
	Enrollments Enrollments
	Progress    Progress
}

// NewPages creates the use case.
func NewPages(repo Repository, d PageDeps) *Pages {
	return &Pages{repo: repo, categories: d.Categories, users: d.Users, students: d.Students,
		enrolled: d.Enrollments, progress: d.Progress}
}

// CoursePage returns the page of a published course that is not hidden; any other course
// gives domain.ErrNotFound, so a guest cannot tell a draft from a missing course. userID is
// empty for a guest; an enrolled user also gets their progress.
func (p *Pages) CoursePage(ctx context.Context, courseID, userID string) (CoursePage, error) {
	course, err := p.repo.LoadPublishedCourse(ctx, courseID)
	if err != nil {
		return CoursePage{}, err
	}
	page := CoursePage{Course: course}
	if page.CategorySlug, err = p.categories.CategorySlug(ctx, course.CategoryID); err != nil {
		return CoursePage{}, fmt.Errorf("look up category slug: %w", err)
	}
	names, err := p.users.NamesByID(ctx, []string{course.AuthorID})
	if err != nil {
		return CoursePage{}, fmt.Errorf("look up author name: %w", err)
	}
	page.AuthorName = names[course.AuthorID]
	if p.students != nil {
		if page.StudentsCount, err = p.students.CountStudents(ctx, courseID); err != nil {
			return CoursePage{}, fmt.Errorf("count students: %w", err)
		}
	}
	if userID != "" && p.enrolled != nil && p.progress != nil {
		if page.Enrollment, err = p.enrollment(ctx, course, userID); err != nil {
			return CoursePage{}, err
		}
	}
	return page, nil
}

func (p *Pages) enrollment(ctx context.Context, course domain.Course, userID string) (*PageEnrollment, error) {
	at, ok, err := p.enrolled.EnrolledAt(ctx, userID, course.ID)
	if err != nil {
		return nil, fmt.Errorf("look up enrollment: %w", err)
	}
	if !ok {
		return nil, nil
	}
	var lessonIDs []string
	for _, m := range course.Modules {
		for _, l := range m.Lessons {
			lessonIDs = append(lessonIDs, l.ID)
		}
	}
	done, percent, err := p.progress.LessonProgress(ctx, userID, lessonIDs)
	if err != nil {
		return nil, fmt.Errorf("read progress: %w", err)
	}
	return &PageEnrollment{EnrolledAt: at, CompletedLessonIDs: done, Total: len(lessonIDs), Percent: percent}, nil
}

// LessonIDs returns all lesson IDs of a course in their order.
func (p *Pages) LessonIDs(ctx context.Context, courseID string) ([]string, error) {
	return p.repo.LessonIDs(ctx, courseID)
}

// PublishedPrice returns the price in cents of a published course that is not hidden; any
// other course gives domain.ErrNotFound. The enrollment module uses it (FR-LRN-01).
func (p *Pages) PublishedPrice(ctx context.Context, courseID string) (int, error) {
	return p.repo.PublishedPrice(ctx, courseID)
}
