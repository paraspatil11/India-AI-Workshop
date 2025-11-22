package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                      string
	FirebaseProjectID         string
	FirebaseCredentialsPath   string
	FirebaseCredentialsJSON   string
	AdminPassword             string
	AttendeesSubcollectionID  string
	FrontendURL               string
	JWTSecret                 string
}

var AppConfig *Config

func Load() error {
	// Load .env file if it exists (for local development)
	// Try current directory first, then parent directory
	_ = godotenv.Load()
	if _, err := os.Stat(".env"); os.IsNotExist(err) {
		_ = godotenv.Load("../.env")
	}

	AppConfig = &Config{
		Port:                     getEnv("PORT", "8080"),
		FirebaseProjectID:        getEnv("FIREBASE_PROJECT_ID", ""),
		FirebaseCredentialsPath:  getEnv("FIREBASE_SERVICE_ACCOUNT_PATH", ""),
		FirebaseCredentialsJSON:  getEnv("FIREBASE_CREDENTIALS_JSON", ""),
		AdminPassword:            getEnv("ADMIN_PASSWORD", ""),
		AttendeesSubcollectionID: getEnv("ATTENDEES_SUBCOLLECTION_ID", "attendees"),
		FrontendURL:              getEnv("FRONTEND_URL", "http://localhost:5173"),
		JWTSecret:                getEnv("JWT_SECRET", "default-secret-change-in-production"),
	}

	if AppConfig.FirebaseProjectID == "" {
		return fmt.Errorf("FIREBASE_PROJECT_ID is required")
	}

	if AppConfig.AdminPassword == "" {
		return fmt.Errorf("ADMIN_PASSWORD is required")
	}

	return nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

