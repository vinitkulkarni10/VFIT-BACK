package config

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

// ConnectDB initializes the PostgreSQL database connection
func ConnectDB() *gorm.DB {
	// Build DSN from environment variables with fallback defaults
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		getEnv("DB_HOST", "127.0.0.1"),
		getEnv("DB_USER", "postgres"),
		getEnv("DB_PASSWORD", "Vinit@007"),
		getEnv("DB_NAME", "vfitdb"),
		getEnv("DB_PORT", "5432"),
	)

	// Open the database connection
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("❌ Failed to connect to database: %v", err)
	}

	// Assign to global variable so other packages can use it
	DB = db
	log.Println("✅ Database connected successfully")
	return DB
}

// getEnv fetches environment variable or returns fallback value
func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
