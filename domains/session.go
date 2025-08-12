package domains

import (
	"context"
	"time"
)

type Session struct {
	ID          uint      `json:"id" gorm:"primaryKey;column:id"`
	Title       string    `json:"title" gorm:"column:title;not null"`
	CourseID    uint      `json:"course_id" gorm:"column:course_id;not null"`
	Date        time.Time `json:"date" gorm:"column:date;type:date;not null"`
	Description string    `json:"description" gorm:"column:description;type:text"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	
	// Relations - akan di-load saat dibutuhkan
	Course   Course `json:"course" gorm:"foreignKey:CourseID;references:ID"`
}
func (Session) TableName() string {
    return "session"
}

type SessionUsecase interface {
	CreateSession(ctx context.Context, session *Session) error
	GetAllSession(ctx context.Context) ([]Session, error)
	GetSessionByID(ctx context.Context, id uint) (*Session, error)
	UpdateSession(ctx context.Context, session *Session) error
	DeleteSession(ctx context.Context, id uint) error
	GetSessionByCourseID(ctx context.Context, CourseID uint) ([]Session, error)
}

type SessionRepository interface {
	Create(ctx context.Context, entity *Session) error
	GetAll(ctx context.Context) ([]Session, error)
	GetByID(ctx context.Context, id uint) (*Session, error)
	Update(ctx context.Context, entity *Session) error
	Delete(ctx context.Context, id uint) error
	GetByCourseID(ctx context.Context, CourseID uint) ([]Session, error)
}
