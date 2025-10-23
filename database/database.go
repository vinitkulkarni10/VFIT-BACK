package database

import (
	"fmt"
	"log"
	"os"
	"vfitbackend/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	// Build DSN from environment variables, with fallback defaults
	dsn := fmt.Sprintf(
		"user=%s password=%s dbname=%s host=%s port=%s sslmode=disable",
		getEnv("DB_USER", "postgres"),
		getEnv("DB_PASSWORD", "Vinit@007"),
		getEnv("DB_NAME", "vfitdb"),
		getEnv("DB_HOST", "127.0.0.1"),
		getEnv("DB_PORT", "5432"),
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("❌ Failed to connect database: %v", err)
	}

	DB = db
	log.Println("✅ Database connected successfully")
	if err := DB.AutoMigrate(
		&models.User{},
		&models.Venue{},
		&models.Facility{},
		&models.Sport{},
		&models.Rating{},
		&models.Booking{},
		&models.Payment{},
	); err != nil {
		log.Fatalf("❌ Auto-migration failed: %v", err)
	}

}

// helper to read env variables with fallback
func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
