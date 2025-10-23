package models

import "time"

type Slot struct {
	ID        uint      `gorm:"primaryKey"`
	VenueID   uint      `json:"venue_id"`
	UserID    uint      `json:"user_id"`
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
	Status    string    `json:"status"`
	CreatedAt time.Time
	UpdatedAt time.Time
}
