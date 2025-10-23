package controllers

import (
	"net/http"
	"vfitbackend/config"
	"vfitbackend/models"

	"github.com/gin-gonic/gin"
)

func CreateOrder(c *gin.Context) {
	var p models.Payment
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	p.Status = "INITIATED"
	if err := config.DB.Create(&p).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"payment": p})
}
