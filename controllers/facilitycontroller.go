package controllers

import (
	"net/http"
	"strconv"
	"vfitbackend/database"
	"vfitbackend/models"

	"github.com/gin-gonic/gin"
)

// CreateFacility - POST /facilities
// Adds a new facility with latitude and longitude (used for Google Maps)
func CreateFacility(c *gin.Context) {
	var f models.Facility

	// Bind incoming JSON to the struct
	if err := c.ShouldBindJSON(&f); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate required fields
	if f.Name == "" || f.SportID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name and sport_id are required"})
		return
	}

	// Create facility in the database
	if err := database.DB.Create(&f).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":  "Facility created successfully",
		"facility": f,
	})
}

// ListFacilities - GET /facilities
// Optionally filters by ?sport_id=
func ListFacilities(c *gin.Context) {
	sportIDStr := c.Query("sport_id")
	var facilities []models.Facility

	if sportIDStr != "" {
		sportID, err := strconv.Atoi(sportIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid sport_id"})
			return
		}
		database.DB.Where("sport_id = ?", sportID).Find(&facilities)
	} else {
		database.DB.Find(&facilities)
	}

	c.JSON(http.StatusOK, gin.H{
		"count":      len(facilities),
		"facilities": facilities,
	})
}

// GetFacility - GET /facilities/:id
// Fetch a single facility by ID
func GetFacility(c *gin.Context) {
	id := c.Param("id")
	var f models.Facility

	if err := database.DB.First(&f, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Facility not found"})
		return
	}

	c.JSON(http.StatusOK, f)
}

// DeleteFacility - DELETE /facilities/:id
// Allows removing a facility if needed
func DeleteFacility(c *gin.Context) {
	id := c.Param("id")

	if err := database.DB.Delete(&models.Facility{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Facility deleted successfully"})
}
