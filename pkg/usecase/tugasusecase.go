package usecase

import (
	"be-dummy/domains"
	"be-dummy/pkg/repository"
	"context"
	"fmt"
)

type AssignmentUsecase struct {
	repo *repository.GenericRepository[domains.Assignment]
}

func NewAssignmentUsecase(repo *repository.GenericRepository[domains.Assignment]) *AssignmentUsecase {
	return &AssignmentUsecase{repo: repo}
}

func (u *AssignmentUsecase) GetAllAssignments(ctx context.Context) ([]domains.Assignment, error) {
	var assignments []domains.Assignment
err := u.repo.FindAllWithPreload(ctx, &assignments,
    "Session", "Session.Course", "Session.Course.Mentor",
    "Participants", "Participants.User",
    "Course", "Course.Mentor",
)
	return assignments, err
}

func (u *AssignmentUsecase) CreateAssignment(ctx context.Context, assignment *domains.Assignment) error {
	// Set default status if not provided
	if assignment.Status == "" {
		assignment.Status = "not_submitted"
	}
	// Validasi status hanya boleh: not_submitted, not_reviewed, graded
	switch assignment.Status {
	case "not_submitted", "not_reviewed", "graded":
		// valid
	default:
		return fmt.Errorf("status assignment tidak valid: %s", assignment.Status)
	}
	return u.repo.Create(ctx, assignment)
}

func (u *AssignmentUsecase) GetAssignmentByID(ctx context.Context, id uint) (*domains.Assignment, error) {
	assignment, err := u.repo.GetByIDWithPreload(ctx, id,
    "Session", "Session.Course", "Session.Course.Mentor",
    "Participants", "Participants.User",
    "Course", "Course.Mentor",
)
	return assignment, err
}

func (u *AssignmentUsecase) UpdateAssignment(ctx context.Context, assignment *domains.Assignment) error {
	// Update status based on conditions
	if assignment.FilePath != "" && assignment.Score == nil {
		assignment.Status = "not_reviewed"
	} else if assignment.Score != nil {
		assignment.Status = "graded"
	} else if assignment.FilePath == "" {
		assignment.Status = "not_submitted"
	}
	// Validasi status
	switch assignment.Status {
	case "not_submitted", "not_reviewed", "graded":
		// valid
	default:
		return fmt.Errorf("status assignment tidak valid: %s", assignment.Status)
	}
	return u.repo.Update(ctx, assignment)
}

func (u *AssignmentUsecase) DeleteAssignment(ctx context.Context, id uint) error {
	return u.repo.Delete(ctx, id)
}

func (u *AssignmentUsecase) GetAssignmentByCourseID(ctx context.Context, CourseID uint) ([]domains.Assignment, error) {
	var allAssignments []domains.Assignment
	err := u.repo.FindAll(ctx, &allAssignments)
	if err != nil {
		return nil, err
	}

	var CourseAssignments []domains.Assignment
	for _, assignment := range allAssignments {
		if assignment.CourseID == CourseID {
			CourseAssignments = append(CourseAssignments, assignment)
		}
	}

	return CourseAssignments, nil
}

func (u *AssignmentUsecase) GetAssignmentByPesertaID(ctx context.Context, pesertaID uint) ([]domains.Assignment, error) {
	var allAssignments []domains.Assignment
	err := u.repo.FindAll(ctx, &allAssignments)
	if err != nil {
		return nil, err
	}

	var participantsAssignments []domains.Assignment
	for _, assignment := range allAssignments {
		if assignment.ParticipantsID == pesertaID {
			participantsAssignments = append(participantsAssignments, assignment)
		}
	}

	return participantsAssignments, nil
}

func (u *AssignmentUsecase) UpdateScore(ctx context.Context, assignmentID uint, score float64) error {
	assignment, err := u.repo.GetByID(ctx, assignmentID)
	if err != nil {
		return fmt.Errorf("assignment tidak ditemukan: %v", err)
	}

	assignment.Score = &score
	assignment.Status = "graded"

	return u.repo.Update(ctx, assignment)
}
