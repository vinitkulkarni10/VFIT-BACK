package routes

import (
	"vfitbackend/controllers"

	"github.com/gin-gonic/gin"
)

func BookingRoutes(r *gin.Engine) {
	api := r.Group("/api/bookings")
	{
		api.POST("/", controllers.CreateBooking)
		api.GET("/", controllers.ListBookings)
	}
}
