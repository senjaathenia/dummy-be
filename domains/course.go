package domains

import (
	"context"
	"time"
)

type Course struct {
    ID          uint      `json:"id" gorm:"primaryKey;column:id"`
    Name        string    `json:"name" gorm:"column:name;not null"`
    Description string    `json:"description" gorm:"column:description;type:text"`
    MentorID    uint      `json:"mentor_id" gorm:"column:mentor_id;not null"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
    Mentor      User      `json:"mentor" gorm:"foreignKey:MentorID;references:ID"`
    Participants []Participants `json:"participants" gorm:"foreignKey:CourseID;references:ID"`
}

func (Course) TableName() string {
    return "course"
}

type CourseUsecase interface {
	CreateCourse(ctx context.Context, course *Course) error
	GetAllCourse(ctx context.Context) ([]Course, error)
	GetCourseByID(ctx context.Context, id uint) (*Course, error)
	UpdateCourse(ctx context.Context, course *Course) error
	DeleteCourse(ctx context.Context, id uint) error
	GetCourseByMentorID(ctx context.Context, mentorID uint) ([]Course, error)
}

type CourseRepository interface {
	Create(ctx context.Context, entity *Course) error
	GetAll(ctx context.Context) ([]Course, error)
	GetByID(ctx context.Context, id uint) (*Course, error)
	Update(ctx context.Context, entity *Course) error
	Delete(ctx context.Context, id uint) error
	FindAllWithPreload(ctx context.Context, out *[]Course, preloads ...string) error
	GetByMentorID(ctx context.Context, mentorID uint) ([]Course, error)
	GetByIDWithPreload(ctx context.Context, id uint, preloads ...string)
}
