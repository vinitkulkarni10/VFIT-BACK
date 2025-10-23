package models

import (
	"time"

	"gorm.io/gorm"
)

type Facility struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	Name         string   `json:"name" gorm:"not null"`
	Description  string   `json:"description"`
	SportID      uint     `json:"sport_id" gorm:"index"` // FK to sports table
	Address      string   `json:"address"`
	Latitude     *float64 `json:"latitude"`  // optional
	Longitude    *float64 `json:"longitude"` // optional
	PricePerHour float64  `json:"price_per_hour"`
	OwnerID      *uint    `json:"owner_id"` // optional: owner (gym owner) user id
}
