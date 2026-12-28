package models

import "time"

const (
	ListingOperationRent = "rent"
	ListingOperationSale = "sale"

	ListingStatusDraft     = "draft"
	ListingStatusPublished = "published"
	ListingStatusPaused    = "paused"
)

type Listing struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	OwnerID       uint      `gorm:"not null;index" json:"owner_id"`
	OperationType string    `gorm:"size:10;not null;index" json:"operation_type"`
	PropertyType  string    `gorm:"size:40;not null" json:"property_type"`
	Title         string    `gorm:"size:150;not null" json:"title"`
	Description   string    `gorm:"type:text;not null;default:''" json:"description"`
	Price         float64   `gorm:"type:numeric(12,2);not null" json:"price"`
	Currency      string    `gorm:"size:3;not null;default:PEN" json:"currency"`
	Region        string    `gorm:"size:80;not null" json:"region"`
	Province      string    `gorm:"size:80;not null" json:"province"`
	District      string    `gorm:"size:80;not null" json:"district"`
	Address       string    `gorm:"type:text;not null" json:"address"`
	Bedrooms      int       `gorm:"not null;default:0" json:"bedrooms"`
	Bathrooms     int       `gorm:"not null;default:0" json:"bathrooms"`
	AreaM2        *float64  `gorm:"type:numeric(10,2)" json:"area_m2,omitempty"`
	Amenities     string    `gorm:"type:jsonb;not null;default:'[]'" json:"amenities"`
	Images        string    `gorm:"type:jsonb;not null;default:'[]'" json:"-"`
	Status        string    `gorm:"size:20;not null;default:draft;index" json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (Listing) TableName() string { return "listings" }
