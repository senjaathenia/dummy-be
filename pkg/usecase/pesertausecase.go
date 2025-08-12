package usecase

import (
	"be-dummy/domains"
	"be-dummy/pkg/repository"
	"context"
)

type ParticipantsUsecase struct {
	repo *repository.GenericRepository[domains.Participants]
}

func NewParticipantsUsecase(repo *repository.GenericRepository[domains.Participants]) *ParticipantsUsecase {
	return &ParticipantsUsecase{repo: repo}
}

func (u *ParticipantsUsecase) GetAllParticipants(ctx context.Context) ([]domains.Participants, error) {
	var participants []domains.Participants
	err := u.repo.FindAll(ctx, &participants)
	return participants, err
}

func (u *ParticipantsUsecase) CreateParticipants(ctx context.Context, participants *domains.Participants) error {
	return u.repo.Create(ctx, participants)
}

func (u *ParticipantsUsecase) GetParticipantsByID(ctx context.Context, id uint) (*domains.Participants, error) {
	return u.repo.GetByID(ctx, id)
}

func (u *ParticipantsUsecase) UpdateParticipants(ctx context.Context, participants *domains.Participants) error {
	return u.repo.Update(ctx, participants)
}

func (u *ParticipantsUsecase) DeleteParticipants(ctx context.Context, id uint) error {
	return u.repo.Delete(ctx, id)
}

func (u *ParticipantsUsecase) GetParticipantsByUserID(ctx context.Context, userID uint) ([]domains.Participants, error) {
	var allParticipants []domains.Participants
	err := u.repo.FindAll(ctx, &allParticipants)
	if err != nil {
		return nil, err
	}

	var userParticipants []domains.Participants
	for _, participant := range allParticipants {
		if participant.UserID == userID {
			userParticipants = append(userParticipants, participant)
		}
	}

	return userParticipants, nil
}

func (u *ParticipantsUsecase) GetParticipantsByCourseID(ctx context.Context, CourseID uint) ([]domains.Participants, error) {
	var allParticipants []domains.Participants
	err := u.repo.FindAll(ctx, &allParticipants)
	if err != nil {
		return nil, err
	}

	var courseParticipants []domains.Participants
	for _, participant := range allParticipants {
		if participant.CourseID == CourseID {
			courseParticipants = append(courseParticipants, participant)
		}
	}

	return courseParticipants, nil
}
