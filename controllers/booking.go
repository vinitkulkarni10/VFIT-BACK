package controllers

import (
	"net/http"
	"vfitbackend/database"
	"vfitbackend/models"

	"github.com/gin-gonic/gin"
)

// CreateBooking handles slot booking with overlap prevention
func CreateBooking(c *gin.Context) {
	var input models.Booking
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if input.StartTime.IsZero() || input.EndTime.IsZero() || input.EndTime.Before(input.StartTime) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid start or end time"})
		return
	}
	// Check for overlapping bookings for the same facility
	var overlap models.Booking
	err := database.DB.
		Where(`facility_id = ? AND status != 'CANCELLED' 
               AND ((start_time < ? AND end_time > ?) 
               OR (start_time >= ? AND start_time < ?))`,
			input.FacilityID, input.EndTime, input.StartTime,
			input.StartTime, input.EndTime).
		First(&overlap).Error
	if err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "slot already booked"})
		return
	}
	input.Status = "CONFIRMED"
	if err := database.DB.Create(&input).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "booking confirmed", "booking": input})
}

func ListBookings(c *gin.Context) {
	var bookings []models.Booking
	database.DB.Find(&bookings)
	c.JSON(http.StatusOK, gin.H{"bookings": bookings})
}
