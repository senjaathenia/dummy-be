package domains

import "context"

type User struct {
	ID   uint   `json:"id" gorm:"primaryKey;column:id"`
	Name string `json:"name" gorm:"column:name;not null"`
	Role string `json:"role" gorm:"column:role;not null;check:role IN ('Admin', 'Mentor', 'Peserta')"`
}

// TableName overrides the table name used by User to `user`
func (User) TableName() string {
	return "user"
}

type UserUsecase interface {
	CreateUser(ctx context.Context, user *User) error
	GetAllUsers(ctx context.Context) ([]User, error)
	GetUserByID(ctx context.Context, id uint) (*User, error)
	UpdateUser(ctx context.Context, user *User) error
	DeleteUser(ctx context.Context, id uint) error
}

type UserRepository interface {
	Create(ctx context.Context, entity *User) error
	GetAll(ctx context.Context) ([]User, error)
	GetByID(ctx context.Context, id uint) (*User, error)
	Update(ctx context.Context, entity *User) error
	Delete(ctx context.Context, id uint) error
}