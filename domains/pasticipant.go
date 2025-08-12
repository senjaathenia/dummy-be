package domains

import (
	"context"
	"time"
)

type Participants struct {
	ID       uint      `json:"id" gorm:"primaryKey;column:id"`
	UserID   uint      `json:"user_id" gorm:"column:user_id;not null"`
	CourseID  uint      `json:"course_id" gorm:"column:course_id;not null"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	
	// Relations - akan di-load saat dibutuhkan untuk avoid circular dependency
	User     User  `json:"user" gorm:"foreignKey:UserID;references:ID"`
	Course   Course `json:"course" gorm:"foreignKey:CourseID;references:ID"`
}

type ParticipantsUsecase interface {
	CreateParticipants(ctx context.Context, participants *Participants) error
	GetAllParticipants(ctx context.Context) ([]Participants, error)
	GetParticipantsByID(ctx context.Context, id uint) (*Participants, error)
	UpdateParticipants(ctx context.Context, participants *Participants) error
	DeleteParticipants(ctx context.Context, id uint) error
	GetParticipantsByUserID(ctx context.Context, userID uint) ([]Participants, error)
	GetParticipantsByCourseID(ctx context.Context, CourseID uint) ([]Participants, error)
}

type ParticipantsRepository interface {
	Create(ctx context.Context, entity *Participants) error
	GetAll(ctx context.Context) ([]Participants, error)
	GetByID(ctx context.Context, id uint) (*Participants, error)
	Update(ctx context.Context, entity *Participants) error
	Delete(ctx context.Context, id uint) error
	GetByUserID(ctx context.Context, userID uint) ([]Participants, error)
	GetByCourseID(ctx context.Context, CourseID uint) ([]Participants, error)
}
