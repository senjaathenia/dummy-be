package domains

import (
	"context"
	"time"
)

type Assignment struct {
	ID           uint      `json:"id" gorm:"primaryKey;column:id"`
	Title        string    `json:"title" gorm:"column:title;not null"`
	SessionID    uint      `json:"session_id" gorm:"column:session_id;not null"`
	ParticipantsID    uint      `json:"participant_id" gorm:"column:participant_id;not null"`
	CourseID    uint      `json:"course_id" gorm:"column:course_id;not null"`
	FilePath     string    `json:"file_path" gorm:"column:file_path;not null"`
	Score        *float64  `json:"score" gorm:"column:score;type:numeric(5,2)"` // pointer untuk handle null value
	Status       string    `json:"status" gorm:"type:varchar(20);default:'not_submitted'"` // not_submitted, not_reviewed, graded
	Date         time.Time `json:"date" gorm:"column:date;type:date"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	
	// Relations - akan di-load saat dibutuhkan untuk avoid circular dependency
	Session    Session `json:"session" gorm:"foreignKey:SessionID;references:ID"`
	Participants      Participants   `json:"participants" gorm:"foreignKey:ParticipantsID;references:ID"`
	Course           Course         `json:"course" gorm:"foreignKey:CourseID;references:ID"`
}

func (Assignment) TableName() string {
	return "assignment"
}

type AssignmentUsecase interface {
	CreateAssignment(ctx context.Context, assignment *Assignment) error
	GetAllAssignments(ctx context.Context) ([]Assignment, error)
	GetAssignmentByID(ctx context.Context, id uint) (*Assignment, error)
	UpdateAssignment(ctx context.Context, assignment *Assignment) error
	DeleteAssignment(ctx context.Context, id uint) error
	GetAssignmentBySessionID(ctx context.Context, sessionID uint) ([]Assignment, error)
	GetAssignmentByParticipantID(ctx context.Context, participantID uint) ([]Assignment, error)
	UpdateScore(ctx context.Context, assignmentID uint, score float64) error
}

type AssignmentRepository interface {
	Create(ctx context.Context, entity *Assignment) error
	GetAll(ctx context.Context) ([]Assignment, error)
	GetByID(ctx context.Context, id uint) (*Assignment, error)
	Update(ctx context.Context, entity *Assignment) error
	Delete(ctx context.Context, id uint) error
	GetBySessionID(ctx context.Context, sessionID uint) ([]Assignment, error)
	GetByParticipantID(ctx context.Context, participantID uint) ([]Assignment, error)
}
