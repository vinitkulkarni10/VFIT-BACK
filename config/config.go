package config

import (
    "fmt"
    "os"
)

type configuration struct {
    DBUrl string
    Port  string
    JwtKey string
}

var AppConfig configuration

func LoadConfig() {
    // load from env if available, else defaults
    db := os.Getenv("DATABASE_URL")
    if db == "" {
        // default local postgres (adjust password/dbname)
        db = "host=localhost user=postgres password=postgres dbname=fitnessapp port=5432 sslmode=disable"
    }
    port := os.Getenv("APP_PORT")
    if port == "" {
        port = "8080"
    }
    jwt := os.Getenv("JWT_SECRET")
    if jwt == "" {
        jwt = "replace_with_secure_secret"
    }
    AppConfig = configuration{
        DBUrl: db,
        Port: port,
        JwtKey: jwt,
    }
    fmt.Println("Loaded config. Port:", port)
}
