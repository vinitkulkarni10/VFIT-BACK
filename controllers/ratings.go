package controllers

import (
	"net/http"
	"strconv"
	"vfitbackend/database"
	"vfitbackend/models"

	"github.com/gin-gonic/gin"
)

// CreateRating handles POST /ratings
func CreateRating(c *gin.Context) {
	var rating models.Rating
	if err := c.ShouldBindJSON(&rating); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate score
	if rating.Score < 1 || rating.Score > 5 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Score must be between 1 and 5"})
		return
	}

	// Save to DB
	if err := database.DB.Create(&rating).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not save rating"})
		return
	}

	c.JSON(http.StatusOK, rating)
}

// GetVenueRatings handles GET /ratings/venue/:id
func GetVenueRatings(c *gin.Context) {
	venueID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid venue ID"})
		return
	}

	var ratings []models.Rating
	if err := database.DB.Where("gym_id = ?", venueID).Find(&ratings).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch ratings"})
		return
	}

	c.JSON(http.StatusOK, ratings)
}
