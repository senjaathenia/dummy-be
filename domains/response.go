package domains

import "time"

type Response struct {
	Message string        `json:"message"`
	Data    interface{}   `json:"data"`
	Errors  []ErrorDetail `json:"errors"`
	Code    int           `json:"code"`
}

type LoginResponse struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Token string `json:"token"`
}

type RegisterResponse struct {
	ID          int           `gorm:"primary_key;auto_increment" json:"id"`
	Name        string        `gorm:"not null" json:"name"`
	Email       string        `gorm:"unique;not null" json:"email"`
	Password    string        `gorm:"not null" json:"-"`
	RoleID      int           `gorm:"column:role_id" json:"role_id"`
	Role        *Roles        `gorm:"foreignKey:RoleID;references:ID" json:"role,omitempty"` // Relasi tetap dikenali
	Permissions []Permissions `gorm:"many2many:user_permissions" json:"permissions"`
	Token       string        `json:"token"`
	CreatedAt   time.Time     `json:"created_at" gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt   time.Time     `json:"updated_at" gorm:"default:CURRENT_TIMESTAMP"`
	DeletedAt   *time.Time    `json:"deleted_at" gorm:"index"`
}

type ErrorDetail struct {
	Message   string `json:"message"`
	Parameter string `json:"parameter"`
}

type Roles struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Permissions struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}
