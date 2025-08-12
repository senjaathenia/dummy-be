package usecase

import (
	"be-dummy/domains"
	"be-dummy/pkg/repository"
	"context"
)

type SessionUsecase struct {
	repo *repository.GenericRepository[domains.Session]
}

func NewSessionUsecase(repo *repository.GenericRepository[domains.Session]) *SessionUsecase {
	return &SessionUsecase{repo: repo}
}

func (u *SessionUsecase) GetAllSession(ctx context.Context) ([]domains.Session, error) {
    var session []domains.Session
    err := u.repo.FindAllWithPreload(ctx, &session, "Course", "Course.Mentor")
    return session, err
}


func (u *SessionUsecase) CreateSession(ctx context.Context, session *domains.Session) error {
	return u.repo.Create(ctx, session)
}

func (u *SessionUsecase) GetSessionByID(ctx context.Context, id uint) (*domains.Session, error) {
	return u.repo.GetByID(ctx, id)
}

func (u *SessionUsecase) UpdateSession(ctx context.Context, session *domains.Session) error {
	return u.repo.Update(ctx, session)
}

func (u *SessionUsecase) DeleteSession(ctx context.Context, id uint) error {
	return u.repo.Delete(ctx, id)
}

func (u *SessionUsecase) GetSessionByCourseID(ctx context.Context, CourseID uint) ([]domains.Session, error) {
	var allSession []domains.Session
	err := u.repo.FindAll(ctx, &allSession)
	if err != nil {
		return nil, err
	}

	var CourseSession []domains.Session
	for _, session := range allSession {
		if session.CourseID == CourseID {
			CourseSession = append(CourseSession, session)
		}
	}

	return CourseSession, nil
}
