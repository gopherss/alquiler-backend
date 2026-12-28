package models

import "time"

const (
	UserRoleUser  = "user"
	UserRoleAdmin = "admin"

	UserStatusActive   = "active"
	UserStatusDisabled = "disabled"
)

type User struct {
	ID             uint       `gorm:"primaryKey" json:"id"`
	Name           string     `gorm:"size:120;not null" json:"name"`
	Email          string     `gorm:"size:255;not null" json:"email"`
	PasswordHash   string     `gorm:"size:255;not null" json:"-"`
	Role           string     `gorm:"size:20;not null;default:user" json:"role"`
	Status         string     `gorm:"size:20;not null;default:active" json:"status"`
	DisabledAt     *time.Time `json:"disabled_at,omitempty"`
	DisabledReason string     `gorm:"type:text" json:"disabled_reason,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

func (User) TableName() string {
	return "users"
}
