package controllers

import (
	"net/http"
	"strconv"
	"vfitbackend/config"
	"vfitbackend/models"

	"github.com/gin-gonic/gin"
)

// Book slot for a venue (sports facility)
func BookSlot(c *gin.Context) {
	venueID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid venue id"})
		return
	}
	var input models.Slot
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	input.VenueID = uint(venueID)
	// This is the critical overlap logic!
	var conflict models.Slot
	err = config.DB.Where(
		"venue_id = ? AND NOT (end_time <= ? OR start_time >= ?) AND (status = ? OR status = ?)",
		input.VenueID, input.StartTime, input.EndTime, "PENDING", "CONFIRMED",
	).First(&conflict).Error
	if err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "This slot is already booked or overlaps another booking."})
		return
	}

	if err := config.DB.Create(&input).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"slot": input})
}

func ListSlotsByVenue(c *gin.Context) {
	venueID := c.Param("id")
	var slots []models.Slot
	config.DB.Where("venue_id = ?", venueID).Find(&slots)
	c.JSON(http.StatusOK, gin.H{"slots": slots})
}
