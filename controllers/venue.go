package controllers

import (
	"net/http"
	"vfitbackend/config"
	"vfitbackend/models"

	"github.com/gin-gonic/gin"
)

func CreateVenue(c *gin.Context) {
	var venue models.Venue
	if err := c.ShouldBindJSON(&venue); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := config.DB.Create(&venue).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"venue": venue})
}

func ListVenues(c *gin.Context) {
	var venues []models.Venue
	config.DB.Find(&venues)
	c.JSON(http.StatusOK, gin.H{"venues": venues})
}

func GetVenue(c *gin.Context) {
	id := c.Param("id")
	var venue models.Venue
	if err := config.DB.First(&venue, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"venue": venue})
}
