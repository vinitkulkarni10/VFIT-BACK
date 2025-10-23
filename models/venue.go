package models

import "time"

type Venue struct {
	ID          uint     `gorm:"primaryKey"`
	Name        string   `gorm:"not null"`
	Type        string   `json:"type"` // e.g. GYM, BADMINTON, SWIMMING, FOOTBALL
	Address     string   `json:"address"`
	City        string   `json:"city"`
	State       string   `json:"state"`
	ZipCode     string   `json:"zip_code"`
	Phone       string   `json:"phone"`
	Email       string   `json:"email"`
	Latitude    float64  `json:"latitude"`
	Longitude   float64  `json:"longitude"`
	Description string   `json:"description"`
	Images      []string `gorm:"type:text[]" json:"images"`
	Services    []string `gorm:"type:text[]" json:"services"` // e.g. "Coaching", "Equipment Rental"
	Prices      string   `json:"prices"`                      // serialized price map or price range for the sport
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
