package main

import (
	"vfitbackend/controllers"
	"vfitbackend/database"

	"github.com/gin-gonic/gin"
)

func main() {
	database.Connect() // initialize DB

	r := gin.Default()

	// Auth
	r.POST("/register", controllers.Register)
	r.POST("/login", controllers.Login)

	// Venue
	r.POST("/venues", controllers.CreateVenue)
	r.GET("/venues", controllers.ListVenues)
	r.GET("/venues/:id", controllers.GetVenue)

	// Rating
	r.POST("/ratings", controllers.CreateRating)
	r.GET("/ratings/venue/:id", controllers.GetVenueRatings)
	// Sports & Facilities routes
	r.POST("/sports", controllers.CreateSport)
	r.GET("/sports", controllers.ListSports)

	r.POST("/facilities", controllers.CreateFacility)
	r.GET("/facilities", controllers.ListFacilities)
	r.GET("/facilities/:id", controllers.GetFacility)
	// Booking routes
	r.POST("/bookings", controllers.CreateBooking) // POST new booking
	r.GET("/bookings", controllers.ListBookings)   // GET all bookings
	// Facilities

	r.Run(":8080") // start server on port 8080
}
