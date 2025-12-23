package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	// Authentication
	Email    string
	Password string

	// Limits
	DailyLimit      int
	MinDelaySeconds int
	MaxDelaySeconds int

	// Storage paths
	DataDir      string
	SessionFile  string
	ProfilesFile string
	RequestsFile string

	// Search parameters
	SearchKeywords string
	SearchLocation string
	MaxSearchPages int

	// Message template
	MessageTemplate string

	// Browser settings
	Headless    bool
	UserDataDir string
}

func Load() (*Config, error) {
	cfg := &Config{
		Email:           os.Getenv("LINKEDIN_EMAIL"),
		Password:        os.Getenv("LINKEDIN_PASSWORD"),
		DailyLimit:      getEnvAsInt("DAILY_LIMIT", 50),
		MinDelaySeconds: getEnvAsInt("MIN_DELAY_SECONDS", 180),
		MaxDelaySeconds: getEnvAsInt("MAX_DELAY_SECONDS", 480),
		DataDir:         getEnv("DATA_DIR", "./data"),
		SearchKeywords:  getEnv("SEARCH_KEYWORDS", "software engineer"),
		SearchLocation:  getEnv("SEARCH_LOCATION", ""),
		MaxSearchPages:  getEnvAsInt("MAX_SEARCH_PAGES", 2),
		MessageTemplate: getEnv("MESSAGE_TEMPLATE", "Hi {name}, I'd love to connect!"),
		Headless:        getEnvAsBool("HEADLESS", false),
		UserDataDir:     getEnv("USER_DATA_DIR", "./user-data"),
	}

	// Set file paths
	cfg.SessionFile = cfg.DataDir + "/session.json"
	cfg.ProfilesFile = cfg.DataDir + "/profiles.json"
	cfg.RequestsFile = cfg.DataDir + "/requests.json"

	return cfg, nil
}

func (c *Config) Validate() error {
	if c.Email == "" {
		return fmt.Errorf("LINKEDIN_EMAIL is required")
	}
	if c.Password == "" {
		return fmt.Errorf("LINKEDIN_PASSWORD is required")
	}
	if c.DailyLimit <= 0 {
		return fmt.Errorf("DAILY_LIMIT must be positive")
	}
	return nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

func getEnvAsBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolVal, err := strconv.ParseBool(value); err == nil {
			return boolVal
		}
	}
	return defaultValue
}
