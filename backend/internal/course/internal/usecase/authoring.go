package usecase

import (
	"context"
	"fmt"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/course/internal/domain"
)

// AuthorCourse is a course of an author as the course builder shows it.
type AuthorCourse struct {
	domain.Course
	CategorySlug      string
	ModerationComment string // empty if there is none
}

// Authoring runs the use cases of authors: courses, modules, lessons and their order
// (FR-AUT-02 – FR-AUT-04). The acting user is passed by the caller; the role check is done
// by the router (NFR-SEC-03), the ownership check here.
type Authoring struct {
	tx         Transactor
	repo       Repository
	categories Categories
	comments   ModerationComments // nil until the moderation module is connected
}

// NewAuthoring creates the use cases.
func NewAuthoring(tx Transactor, repo Repository, categories Categories, comments ModerationComments) *Authoring {
	return &Authoring{tx: tx, repo: repo, categories: categories, comments: comments}
}

// CourseInput holds the fields of a new course as they come from the request.
type CourseInput struct {
	Title          string
	Category       string // slug
	Description    *string
	Level          *string
	Language       *string
	TargetAudience *string
	Price          *domain.Price
}

// CreateCourse creates a draft course of the author (FR-AUT-02).
func (a *Authoring) CreateCourse(ctx context.Context, authorID string, in CourseInput) (AuthorCourse, error) {
	f, problems := domain.NewCourseFields(in.Title, in.Category, in.Description, in.Level, in.Language,
		in.TargetAudience, in.Price)
	if in.Category != "" {
		id, err := a.categoryID(ctx, &problems, in.Category)
		if err != nil {
			return AuthorCourse{}, err
		}
		f.CategoryID = id
	}
	if err := problems.Err(); err != nil {
		return AuthorCourse{}, err
	}

	var courseID string
	err := a.tx.WithinTx(ctx, func(ctx context.Context) error {
		var err error
		courseID, err = a.repo.InsertCourse(ctx, authorID, f)
		return err
	})
	if err != nil {
		return AuthorCourse{}, fmt.Errorf("create course: %w", err)
	}
	return a.load(ctx, courseID)
}

// GetCourse returns an own course in any status with its modules and lessons.
func (a *Authoring) GetCourse(ctx context.Context, authorID, courseID string) (AuthorCourse, error) {
	course, err := a.repo.LoadCourse(ctx, courseID)
	if err != nil {
		return AuthorCourse{}, err
	}
	if err := course.CheckAuthorAccess(authorID, false); err != nil {
		return AuthorCourse{}, err
	}
	return a.complete(ctx, course)
}

// UpdateCourse changes the sent fields of an own draft or rejected course.
func (a *Authoring) UpdateCourse(ctx context.Context, authorID, courseID string, change domain.CourseChange) (AuthorCourse, error) {
	if change.Empty() {
		return AuthorCourse{}, &domain.ValidationError{}
	}
	err := a.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := a.lockForChange(ctx, authorID, courseID); err != nil {
			return err
		}
		course, err := a.repo.LoadCourse(ctx, courseID)
		if err != nil {
			return err
		}
		f, problems := change.Apply(course.CourseFields)
		if change.Category.Set && change.Category.Value != nil && *change.Category.Value != "" {
			id, err := a.categoryID(ctx, &problems, *change.Category.Value)
			if err != nil {
				return err
			}
			if id != "" {
				f.CategoryID = id
			}
		}
		if err := problems.Err(); err != nil {
			return err
		}
		return a.repo.UpdateCourseFields(ctx, courseID, f)
	})
	if err != nil {
		return AuthorCourse{}, err
	}
	return a.load(ctx, courseID)
}

// AddModule adds a module at the end of an own course (FR-AUT-03).
func (a *Authoring) AddModule(ctx context.Context, authorID, courseID, title string) (domain.Module, error) {
	var p domain.Problems
	title = domain.CheckTitle(&p, "title", title)
	if err := p.Err(); err != nil {
		return domain.Module{}, err
	}
	var m domain.Module
	err := a.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := a.lockForChange(ctx, authorID, courseID); err != nil {
			return err
		}
		var err error
		if m, err = a.repo.InsertModule(ctx, courseID, title); err != nil {
			return err
		}
		return a.repo.TouchCourse(ctx, courseID)
	})
	return m, err
}

// RenameModule changes the title of a module of an own course.
func (a *Authoring) RenameModule(ctx context.Context, authorID, moduleID, title string) (domain.Module, error) {
	var p domain.Problems
	title = domain.CheckTitle(&p, "title", title)
	if err := p.Err(); err != nil {
		return domain.Module{}, err
	}
	var m domain.Module
	err := a.changeModule(ctx, authorID, moduleID, func(ctx context.Context, courseID string) error {
		var err error
		m, err = a.repo.UpdateModuleTitle(ctx, moduleID, title)
		return err
	})
	return m, err
}

// DeleteModule deletes a module of an own course together with its lessons.
func (a *Authoring) DeleteModule(ctx context.Context, authorID, moduleID string) error {
	return a.changeModule(ctx, authorID, moduleID, func(ctx context.Context, _ string) error {
		return a.repo.DeleteModule(ctx, moduleID)
	})
}

// LessonInput holds the fields of a new lesson as they come from the request.
type LessonInput struct {
	Title       string
	Type        string
	VideoURL    *string
	TextContent *string
}

// AddLesson adds a lesson at the end of a module of an own course (FR-AUT-03, FR-AUT-04).
func (a *Authoring) AddLesson(ctx context.Context, authorID, moduleID string, in LessonInput) (domain.Lesson, error) {
	lesson, err := domain.NewLesson(in.Title, in.Type, in.VideoURL, in.TextContent)
	if err != nil {
		return domain.Lesson{}, err
	}
	err = a.changeModule(ctx, authorID, moduleID, func(ctx context.Context, _ string) error {
		var err error
		lesson, err = a.repo.InsertLesson(ctx, moduleID, lesson)
		return err
	})
	return lesson, err
}

// UpdateLesson changes the sent fields of a lesson of an own course.
func (a *Authoring) UpdateLesson(ctx context.Context, authorID, lessonID string, change domain.LessonChange) (domain.Lesson, error) {
	if change.Empty() {
		return domain.Lesson{}, &domain.ValidationError{}
	}
	var lesson domain.Lesson
	err := a.changeLesson(ctx, authorID, lessonID, func(ctx context.Context) error {
		current, err := a.repo.LoadLesson(ctx, lessonID)
		if err != nil {
			return err
		}
		if lesson, err = change.Apply(current); err != nil {
			return err
		}
		return a.repo.UpdateLesson(ctx, lessonID, lesson)
	})
	return lesson, err
}

// DeleteLesson deletes a lesson of an own course.
func (a *Authoring) DeleteLesson(ctx context.Context, authorID, lessonID string) error {
	return a.changeLesson(ctx, authorID, lessonID, func(ctx context.Context) error {
		return a.repo.DeleteLesson(ctx, lessonID)
	})
}

// ReorderStructure sets the order of all modules and lessons of an own course (FR-AUT-03).
func (a *Authoring) ReorderStructure(ctx context.Context, authorID, courseID string, s domain.Structure) (AuthorCourse, error) {
	err := a.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := a.lockForChange(ctx, authorID, courseID); err != nil {
			return err
		}
		course, err := a.repo.LoadCourse(ctx, courseID)
		if err != nil {
			return err
		}
		if err := domain.CheckStructure(course, s); err != nil {
			return err
		}
		if err := a.repo.SaveStructure(ctx, courseID, s); err != nil {
			return err
		}
		return a.repo.TouchCourse(ctx, courseID)
	})
	if err != nil {
		return AuthorCourse{}, err
	}
	return a.load(ctx, courseID)
}

// lockForChange locks the course and checks that the author may change it.
func (a *Authoring) lockForChange(ctx context.Context, authorID, courseID string) error {
	h, err := a.repo.LockCourse(ctx, courseID)
	if err != nil {
		return err
	}
	return h.CheckAuthorAccess(authorID, true)
}

// changeModule runs fn in a transaction after the checks of the module's course.
func (a *Authoring) changeModule(ctx context.Context, authorID, moduleID string,
	fn func(ctx context.Context, courseID string) error) error {
	return a.tx.WithinTx(ctx, func(ctx context.Context) error {
		courseID, err := a.repo.CourseOfModule(ctx, moduleID)
		if err != nil {
			return err
		}
		if err := a.lockForChange(ctx, authorID, courseID); err != nil {
			return err
		}
		if err := fn(ctx, courseID); err != nil {
			return err
		}
		return a.repo.TouchCourse(ctx, courseID)
	})
}

// changeLesson runs fn in a transaction after the checks of the lesson's course.
func (a *Authoring) changeLesson(ctx context.Context, authorID, lessonID string, fn func(ctx context.Context) error) error {
	return a.tx.WithinTx(ctx, func(ctx context.Context) error {
		courseID, err := a.repo.CourseOfLesson(ctx, lessonID)
		if err != nil {
			return err
		}
		if err := a.lockForChange(ctx, authorID, courseID); err != nil {
			return err
		}
		if err := fn(ctx); err != nil {
			return err
		}
		return a.repo.TouchCourse(ctx, courseID)
	})
}

// categoryID resolves a category slug; an unknown slug is a field problem.
func (a *Authoring) categoryID(ctx context.Context, p *domain.Problems, slug string) (string, error) {
	id, ok, err := a.categories.CategoryID(ctx, slug)
	if err != nil {
		return "", fmt.Errorf("look up category: %w", err)
	}
	if !ok {
		p.Add("category", domain.CodeInvalidValue)
	}
	return id, nil
}

func (a *Authoring) load(ctx context.Context, courseID string) (AuthorCourse, error) {
	course, err := a.repo.LoadCourse(ctx, courseID)
	if err != nil {
		return AuthorCourse{}, err
	}
	return a.complete(ctx, course)
}

// complete adds the data of other modules: the category slug and the moderation comment.
func (a *Authoring) complete(ctx context.Context, course domain.Course) (AuthorCourse, error) {
	slug, err := a.categories.CategorySlug(ctx, course.CategoryID)
	if err != nil {
		return AuthorCourse{}, fmt.Errorf("look up category slug: %w", err)
	}
	out := AuthorCourse{Course: course, CategorySlug: slug}
	if a.comments != nil && course.Status == domain.StatusRejected {
		if out.ModerationComment, err = a.comments.LatestComment(ctx, course.ID); err != nil {
			return AuthorCourse{}, fmt.Errorf("look up moderation comment: %w", err)
		}
	}
	return out, nil
}
