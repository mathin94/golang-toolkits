package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config provides centralized configuration management
type Config struct {
	values map[string]string
}

// New creates a new Config instance
func New() *Config {
	return &Config{
		values: make(map[string]string),
	}
}

// LoadFromEnv loads configuration from environment variables
//
// Example:
//
//	cfg := config.New()
//	cfg.LoadFromEnv()
func (c *Config) LoadFromEnv() {
	for _, env := range os.Environ() {
		parts := strings.SplitN(env, "=", 2)
		if len(parts) == 2 {
			c.values[parts[0]] = parts[1]
		}
	}
}

// Set sets a configuration value
func (c *Config) Set(key, value string) {
	c.values[key] = value
}

// Get retrieves a configuration value
//
// Example:
//
//	port := cfg.Get("PORT", "8080")
func (c *Config) Get(key, defaultValue string) string {
	if value, exists := c.values[key]; exists {
		return value
	}
	return defaultValue
}

// GetInt retrieves an integer configuration value
//
// Example:
//
//	port := cfg.GetInt("PORT", 8080)
func (c *Config) GetInt(key string, defaultValue int) int {
	if value, exists := c.values[key]; exists {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// GetInt64 retrieves an int64 configuration value
func (c *Config) GetInt64(key string, defaultValue int64) int64 {
	if value, exists := c.values[key]; exists {
		if intValue, err := strconv.ParseInt(value, 10, 64); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// GetFloat64 retrieves a float64 configuration value
func (c *Config) GetFloat64(key string, defaultValue float64) float64 {
	if value, exists := c.values[key]; exists {
		if floatValue, err := strconv.ParseFloat(value, 64); err == nil {
			return floatValue
		}
	}
	return defaultValue
}

// GetBool retrieves a boolean configuration value
//
// Example:
//
//	debug := cfg.GetBool("DEBUG", false)
func (c *Config) GetBool(key string, defaultValue bool) bool {
	if value, exists := c.values[key]; exists {
		value = strings.ToLower(value)
		return value == "true" || value == "1" || value == "yes"
	}
	return defaultValue
}

// GetDuration retrieves a duration configuration value
//
// Example:
//
//	timeout := cfg.GetDuration("TIMEOUT", 30*time.Second)
func (c *Config) GetDuration(key string, defaultValue time.Duration) time.Duration {
	if value, exists := c.values[key]; exists {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}

// GetSlice retrieves a slice of strings (comma-separated)
//
// Example:
//
//	hosts := cfg.GetSlice("ALLOWED_HOSTS", []string{"localhost"})
func (c *Config) GetSlice(key string, defaultValue []string) []string {
	if value, exists := c.values[key]; exists && value != "" {
		parts := strings.Split(value, ",")
		result := make([]string, 0, len(parts))
		for _, part := range parts {
			trimmed := strings.TrimSpace(part)
			if trimmed != "" {
				result = append(result, trimmed)
			}
		}
		return result
	}
	return defaultValue
}

// MustGet retrieves a configuration value or panics if not found
func (c *Config) MustGet(key string) string {
	if value, exists := c.values[key]; exists {
		return value
	}
	panic(fmt.Sprintf("required configuration key '%s' not found", key))
}

// MustGetInt retrieves an integer configuration value or panics if not found
func (c *Config) MustGetInt(key string) int {
	if value, exists := c.values[key]; exists {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	panic(fmt.Sprintf("required integer configuration key '%s' not found or invalid", key))
}

// Has checks if a configuration key exists
func (c *Config) Has(key string) bool {
	_, exists := c.values[key]
	return exists
}

// GetAll returns all configuration values
func (c *Config) GetAll() map[string]string {
	result := make(map[string]string)
	for k, v := range c.values {
		result[k] = v
	}
	return result
}

// GetEnv is a convenience function to get an environment variable
//
// Example:
//
//	dbHost := config.GetEnv("DB_HOST", "localhost")
func GetEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// GetEnvInt is a convenience function to get an integer environment variable
func GetEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// GetEnvBool is a convenience function to get a boolean environment variable
func GetEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		value = strings.ToLower(value)
		return value == "true" || value == "1" || value == "yes"
	}
	return defaultValue
}

// MustGetEnv gets an environment variable or panics if not found
func MustGetEnv(key string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	panic(fmt.Sprintf("required environment variable '%s' not found", key))
}

// IsProduction checks if the environment is production
func IsProduction() bool {
	env := strings.ToLower(GetEnv("ENV", "development"))
	return env == "production" || env == "prod"
}

// IsDevelopment checks if the environment is development
func IsDevelopment() bool {
	env := strings.ToLower(GetEnv("ENV", "development"))
	return env == "development" || env == "dev"
}

// IsTest checks if the environment is test
func IsTest() bool {
	env := strings.ToLower(GetEnv("ENV", "development"))
	return env == "test"
}
