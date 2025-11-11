package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds all application configuration
type Config struct {
	Server      ServerConfig
	NWS         NWSConfig
	Temperature TempConfig
	Logging     LogConfig
}

// ServerConfig holds server-specific configuration
type ServerConfig struct {
	Port string
}

// LogConfig holds logging configuration
type LogConfig struct {
	Level  string
	Format string
}

// NWSConfig holds National Weather Service API configuration
type NWSConfig struct {
	BaseURL        string
	RequestTimeout time.Duration
	UserAgent      string
}

// TempConfig holds temperature classification thresholds
type TempConfig struct {
	HotThreshold  int
	ColdThreshold int
}

// Load loads configuration from environment variables with defaults
func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Port: getEnv("PORT", "8080"),
		},
		NWS: NWSConfig{
			BaseURL:        getEnv("NWS_API_BASE_URL", "https://api.weather.gov"),
			RequestTimeout: getDurationEnv("REQUEST_TIMEOUT", 10) * time.Second,
			UserAgent:      getEnv("USER_AGENT", "WeatherApp/1.0 (contact@example.com)"),
		},
		Temperature: TempConfig{
			HotThreshold:  getIntEnv("TEMP_HOT_THRESHOLD", 75),
			ColdThreshold: getIntEnv("TEMP_COLD_THRESHOLD", 50),
		},
		Logging: LogConfig{
			Level:  getEnv("LOG_LEVEL", "info"),
			Format: getEnv("LOG_FORMAT", "json"),
		},
	}
}

// getEnv retrieves an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getIntEnv retrieves an integer environment variable or returns a default value
func getIntEnv(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

// getDurationEnv retrieves a duration environment variable or returns a default value
func getDurationEnv(key string, defaultValue int) time.Duration {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return time.Duration(intVal)
		}
	}
	return time.Duration(defaultValue)
}
