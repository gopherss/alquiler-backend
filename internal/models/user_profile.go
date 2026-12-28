package models

import "time"

const (
	ProfileStatusIncomplete = "incomplete"
	ProfileStatusComplete   = "complete"
)

type UserProfile struct {
	UserID           uint       `gorm:"primaryKey" json:"user_id"`
	FirstName        string     `gorm:"size:80;not null" json:"first_name"`
	PaternalLastName string     `gorm:"size:80;not null" json:"paternal_last_name"`
	MaternalLastName string     `gorm:"size:80;not null" json:"maternal_last_name"`
	DNI              string     `gorm:"size:8;not null;uniqueIndex:idx_user_profiles_dni" json:"dni"`
	BirthDate        time.Time  `gorm:"not null" json:"birth_date"`
	Phone            string     `gorm:"size:9;not null" json:"phone"`
	ContactWhatsapp  bool       `gorm:"not null;default:true" json:"contact_whatsapp"`
	Address          string     `gorm:"type:text;not null;default:''" json:"address"`
	IsTenant         bool       `gorm:"not null;default:true" json:"is_tenant"`
	IsOwner          bool       `gorm:"not null;default:false" json:"is_owner"`
	Occupants        int        `gorm:"not null;default:1" json:"occupants"`
	HasPets          bool       `gorm:"not null;default:false" json:"has_pets"`
	IsSmoker         bool       `gorm:"not null;default:false" json:"is_smoker"`
	Status           string     `gorm:"size:20;not null;default:incomplete" json:"status"`
	CompletedAt      *time.Time `json:"completed_at"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

func (UserProfile) TableName() string {
	return "user_profiles"
}
