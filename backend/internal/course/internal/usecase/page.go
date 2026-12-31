package usecase

import (
	"context"
	"fmt"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/course/internal/domain"
)

// CoursePage is a course as its public page shows it (FR-CAT-05).
type CoursePage struct {
	domain.Course
	CategorySlug  string
	AuthorName    string
	StudentsCount int
}

// Pages returns the public pages of courses. Everyone may open them (NFR-SEC-03: the
// route is open to guests).
type Pages struct {
	repo       Repository
	categories Categories
	users      Users
	students   Students // nil until the enrollment module exists; then the count is 0
}

// NewPages creates the use case.
func NewPages(repo Repository, categories Categories, users Users, students Students) *Pages {
	return &Pages{repo: repo, categories: categories, users: users, students: students}
}

// CoursePage returns the page of a published course that is not hidden; any other course
// gives domain.ErrNotFound, so a guest cannot tell a draft from a missing course.
func (p *Pages) CoursePage(ctx context.Context, courseID string) (CoursePage, error) {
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
	return page, nil
}

// PublishedPrice returns the price in cents of a published course that is not hidden; any
// other course gives domain.ErrNotFound. The enrollment module uses it (FR-LRN-01).
func (p *Pages) PublishedPrice(ctx context.Context, courseID string) (int, error) {
	return p.repo.PublishedPrice(ctx, courseID)
}
