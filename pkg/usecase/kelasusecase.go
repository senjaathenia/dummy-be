package usecase

import (
	"be-dummy/domains"
	"be-dummy/pkg/repository"
	"context"
)

type CourseUsecase struct {
	repo *repository.GenericRepository[domains.Course]
}

func NewCourseUsecase(repo *repository.GenericRepository[domains.Course]) *CourseUsecase {
	return &CourseUsecase{repo: repo}
}

func (u *CourseUsecase) GetAllCourse(ctx context.Context) ([]domains.Course, error) {
    var courses []domains.Course
    err := u.repo.FindAllWithPreload(ctx, &courses, "Mentor", "Participants", "Participants.User")
    return courses, err
}

func (u *CourseUsecase) CreateCourse(ctx context.Context, course *domains.Course) error {
	return u.repo.Create(ctx, course)
}

func (u *CourseUsecase) GetCourseByID(ctx context.Context, id uint) (*domains.Course, error) {
	return u.repo.GetByID(ctx, id)
}

func (u *CourseUsecase) UpdateCourse(ctx context.Context, course *domains.Course) error {
	return u.repo.Update(ctx, course)
}

func (u *CourseUsecase) DeleteCourse(ctx context.Context, id uint) error {
	return u.repo.Delete(ctx, id)
}

func (u *CourseUsecase) GetCourseByMentorID(ctx context.Context, mentorID uint) ([]domains.Course, error) {
	// This would require a custom method in repository or using raw query
	// For now, we'll implement basic functionality using generic repository
	var allCourses []domains.Course
	err := u.repo.FindAll(ctx, &allCourses)
	if err != nil {
		return nil, err
	}

	var mentorCourses []domains.Course
	for _, course := range allCourses {
		if course.MentorID == mentorID {
			mentorCourses = append(mentorCourses, course)
		}
	}

	return mentorCourses, nil
}
