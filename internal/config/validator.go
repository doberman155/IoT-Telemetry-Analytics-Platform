package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
)

// Validator validates configuration from environment variables
type Validator struct {
	logger *slog.Logger
	errors []string
}

// NewValidator creates a new configuration validator
func NewValidator(logger *slog.Logger) *Validator {
	return &Validator{
		logger: logger,
		errors: make([]string, 0),
	}
}

// RequireString validates that a required environment variable is set
func (v *Validator) RequireString(key string) string {
	value := os.Getenv(key)
	if value == "" {
		v.errors = append(v.errors, fmt.Sprintf("required environment variable not set: %s", key))
	}
	return value
}

// OptionalString returns an optional environment variable with default value
func (v *Validator) OptionalString(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

// RequireInt validates that a required integer environment variable is set
func (v *Validator) RequireInt(key string) int {
	value := os.Getenv(key)
	if value == "" {
		v.errors = append(v.errors, fmt.Sprintf("required environment variable not set: %s", key))
		return 0
	}

	intVal, err := strconv.Atoi(value)
	if err != nil {
		v.errors = append(v.errors, fmt.Sprintf("invalid integer value for %s: %s", key, err.Error()))
		return 0
	}
	return intVal
}

// OptionalInt returns an optional integer environment variable with default value
func (v *Validator) OptionalInt(key string, defaultValue int) int {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	intVal, err := strconv.Atoi(value)
	if err != nil {
		v.logger.Warn("Invalid integer for environment variable, using default", "key", key, "error", err)
		return defaultValue
	}
	return intVal
}

// RequireBool validates that a required boolean environment variable is set
func (v *Validator) RequireBool(key string) bool {
	value := os.Getenv(key)
	if value == "" {
		v.errors = append(v.errors, fmt.Sprintf("required environment variable not set: %s", key))
		return false
	}

	boolVal, err := strconv.ParseBool(value)
	if err != nil {
		v.errors = append(v.errors, fmt.Sprintf("invalid boolean value for %s: %s", key, err.Error()))
		return false
	}
	return boolVal
}

// OptionalBool returns an optional boolean environment variable with default value
func (v *Validator) OptionalBool(key string, defaultValue bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	boolVal, err := strconv.ParseBool(value)
	if err != nil {
		v.logger.Warn("Invalid boolean for environment variable, using default", "key", key, "error", err)
		return defaultValue
	}
	return boolVal
}

// RequireOneOf validates that at least one of the given environment variables is set
func (v *Validator) RequireOneOf(keys ...string) string {
	for _, key := range keys {
		if value := os.Getenv(key); value != "" {
			return value
		}
	}
	v.errors = append(v.errors, fmt.Sprintf("at least one of these environment variables must be set: %s", strings.Join(keys, ", ")))
	return ""
}

// ValidateInRange validates that an integer is within a range
func (v *Validator) ValidateInRange(key string, value int, min, max int) {
	if value < min || value > max {
		v.errors = append(v.errors, fmt.Sprintf("environment variable %s must be between %d and %d, got %d", key, min, max, value))
	}
}

// ValidatePositive validates that an integer is positive
func (v *Validator) ValidatePositive(key string, value int) {
	if value <= 0 {
		v.errors = append(v.errors, fmt.Sprintf("environment variable %s must be positive, got %d", key, value))
	}
}

// ValidateMinLength validates that a string meets minimum length
func (v *Validator) ValidateMinLength(key string, value string, minLength int) {
	if len(value) < minLength {
		v.errors = append(v.errors, fmt.Sprintf("environment variable %s must be at least %d characters, got %d", key, minLength, len(value)))
	}
}

// ValidateURL validates that a string is a valid URL
func (v *Validator) ValidateURL(key string, value string) {
	if !strings.HasPrefix(value, "http://") && !strings.HasPrefix(value, "https://") {
		v.errors = append(v.errors, fmt.Sprintf("environment variable %s must be a valid URL, got: %s", key, value))
	}
}

// HasErrors returns true if any validation errors occurred
func (v *Validator) HasErrors() bool {
	return len(v.errors) > 0
}

// Validate checks if all validations passed and returns error if any failed
func (v *Validator) Validate() error {
	if len(v.errors) == 0 {
		return nil
	}
	return fmt.Errorf("configuration validation failed:\n%s", strings.Join(v.errors, "\n"))
}

// GetErrors returns all validation errors
func (v *Validator) GetErrors() []string {
	return v.errors
}

// LogErrors logs all validation errors
func (v *Validator) LogErrors() {
	for _, err := range v.errors {
		v.logger.Error("Configuration error", "error", err)
	}
}
