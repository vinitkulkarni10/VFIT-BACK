package controllers

import (
	"net/http"
	"vfitbackend/database"
	"vfitbackend/models"

	"github.com/gin-gonic/gin"
)

// CreateSport - POST /sports
func CreateSport(c *gin.Context) {
	var s models.Sport
	if err := c.ShouldBindJSON(&s); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if s.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name required"})
		return
	}
	if err := database.DB.Create(&s).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, s)
}

// ListSports - GET /sports
func ListSports(c *gin.Context) {
	var sports []models.Sport
	if err := database.DB.Find(&sports).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, sports)
}
