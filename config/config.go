package config

import (
	"os"
)

type Config struct {
	Host      string
	Port      string
	LogLevel  string
	LogFormat string
	// Add more config fields as needed
	// DatabaseURL string
}

// Load creates a new Config with values from environment variables
func Load() *Config {
	return &Config{
		Host:      getEnv("HOST", ""),
		Port:      getEnv("PORT", "8080"),
		LogLevel:  getEnv("LOG_LEVEL", "info"),
		LogFormat: getEnv("LOG_FORMAT", "text"),
	}
}

// getEnv gets an environment variable with a fallback default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// GetAddr returns the full address string for the server
func (c *Config) GetAddr() string {
	if c.Host == "" {
		return ":" + c.Port // Listen on all interfaces
	}
	return c.Host + ":" + c.Port
}
