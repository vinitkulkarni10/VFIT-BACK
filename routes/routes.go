package routes

import (
	"vfitbackend/controllers"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRoutes(r *gin.Engine, db *gorm.DB) {
	api := r.Group("/api/v1")
	{
		// Auth & user endpoints here

		// Venue endpoints (now supports gyms and all sports)
		api.POST("/venues", controllers.CreateVenue)
		api.GET("/venues", controllers.ListVenues)
		api.GET("/venues/:id", controllers.GetVenue)
		api.POST("/venues/:id/slots", controllers.BookSlot)
		api.GET("/venues/:id/slots", controllers.ListSlotsByVenue)

		// Payment order endpoint
		api.POST("/payment/order", controllers.CreateOrder)

		// More APIs as you add bookings, payments, reviews, etc.
	}
}
