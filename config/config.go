package configs

import (
	"os"

	"github.com/joho/godotenv"
)

// Config is the configuration for the server
type Config struct {
	APIURL    string // http://localhost:8080/api/v1
	AuthToken string // JWT for the currently logged in user
	LogLevel  string
	Transport string // stdio -> no http for now
}

// Load loads the configuration from the environment variables
func Load() (*Config, error) {
	_ = godotenv.Load()

	config := &Config{
		APIURL:    getEnv("API_URL", "http://localhost:8080/api/v1"),
		AuthToken: getEnv("AUTH_TOKEN", getEnv("JWT_TOKEN", "")),
		LogLevel:  getEnv("LOG_LEVEL", "debug"),
		Transport: getEnv("TRANSPORT", "stdio"), // Options: stdio, http
	}

	return config, nil
}

// getEnv gets the environment variable with a default value
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	return value
}
