package models

import (
	"time"
)

type Rating struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `json:"user_id"`    // Add this
	GymID     *uint     `json:"gym_id"`     // Add this
	TrainerID *uint     `json:"trainer_id"` // Add this
	Score     int       `gorm:"not null" json:"score"`
	Comment   string    `json:"comment"`
	CreatedAt time.Time `json:"created_at"`
}
