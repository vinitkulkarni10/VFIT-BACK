package models

import "time"

type Booking struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	UserID     uint      `json:"user_id"`
	VenueID    *uint     `json:"venue_id"`    // keep for backward compatibility (nullable)
	FacilityID *uint     `json:"facility_id"` // new: points to Facility for multi-sport
	StartTime  time.Time `json:"start_time"`
	EndTime    time.Time `json:"end_time"`
	SportType  string    `json:"sport_type"` // optional: helpful for quick filtering
	Status     string    `json:"status"`     // CONFIRMED / CANCELLED
}
