package config

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config holds the application configuration
type Config struct {
	Environment             string
	LogLevel                string
	GoogleFormURL           string
	ExcelFilePath           string
	SheetName               string
	DelayBetweenSubmissions time.Duration
	MaxRetries              int
	LikertMapNumericToText  bool
	FieldMappingFile        string            // Path to field mapping configuration
	FieldMapping            map[string]string // Excel column name to entry.XXXXX mapping
}

// Load reads configuration from environment variables
func Load() (*Config, error) {
	// Load .env file if it exists
	_ = godotenv.Load("config.env")

	delayMs, err := strconv.Atoi(getEnvOrDefault("DELAY_BETWEEN_SUBMISSIONS_MS", "1000"))
	if err != nil {
		delayMs = 1000
	}

	maxRetries, err := strconv.Atoi(getEnvOrDefault("MAX_RETRIES", "3"))
	if err != nil {
		maxRetries = 3
	}

likertMapNumericToText, err := strconv.ParseBool(getEnvOrDefault("LIKERT_MAP_NUMERIC_TO_TEXT", "true"))
		if err != nil {
			likertMapNumericToText = true
	}

	formURL := getEnvOrDefault("GOOGLE_FORM_URL", "")
	// Normalize form URL to ensure it has /formResponse endpoint
	formURL = normalizeFormURL(formURL)

	fieldMappingFile := getEnvOrDefault("FIELD_MAPPING_FILE", "")

	cfg := &Config{
		Environment:             getEnvOrDefault("GO_ENV", "local"),
		LogLevel:                getEnvOrDefault("LOG_LEVEL", "info"),
		GoogleFormURL:           formURL,
		ExcelFilePath:           getEnvOrDefault("EXCEL_FILE_PATH", "./data/answers.xlsx"),
		SheetName:               getEnvOrDefault("SHEET_NAME", "Sheet1"),
		DelayBetweenSubmissions: time.Duration(delayMs) * time.Millisecond,
		MaxRetries:              maxRetries,
		LikertMapNumericToText:  likertMapNumericToText,
		FieldMappingFile:        fieldMappingFile,
		FieldMapping:            make(map[string]string),
	}

	// Load field mapping if provided
	if fieldMappingFile != "" {
		mapping, err := LoadFieldMapping(fieldMappingFile)
		if err != nil {
			return nil, fmt.Errorf("failed to load field mapping: %w", err)
		}
		cfg.FieldMapping = mapping
	}

	return cfg, nil
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if c.GoogleFormURL == "" {
		return newConfigError("GOOGLE_FORM_URL is required")
	}
	if c.ExcelFilePath == "" {
		return newConfigError("EXCEL_FILE_PATH is required")
	}
	return nil
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// ConfigError represents a configuration error
type ConfigError struct {
	Message string
}

func newConfigError(message string) *ConfigError {
	return &ConfigError{Message: message}
}

func (e *ConfigError) Error() string {
	return "configuration error: " + e.Message
}

// normalizeFormURL ensures the form URL has the correct /formResponse endpoint
func normalizeFormURL(formURL string) string {
	if formURL == "" {
		return formURL
	}

	parsedURL, err := url.Parse(formURL)
	if err != nil {
		return formURL
	}

	path := strings.TrimSuffix(parsedURL.Path, "/")
	if strings.HasSuffix(path, "/viewform") {
		path = strings.TrimSuffix(path, "/viewform") + "/formResponse"
	} else if strings.HasSuffix(path, "/edit") {
		path = strings.TrimSuffix(path, "/edit") + "/formResponse"
	} else if !strings.HasSuffix(path, "/formResponse") {
		path = path + "/formResponse"
	}

	parsedURL.Path = path
	parsedURL.RawQuery = ""
	parsedURL.Fragment = ""

	return parsedURL.String()
}

// LoadFieldMapping loads field mapping from a JSON file
func LoadFieldMapping(filePath string) (map[string]string, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read field mapping file: %w", err)
	}

	var mapping map[string]string
	if err := json.Unmarshal(data, &mapping); err != nil {
		return nil, fmt.Errorf("failed to parse field mapping file: %w", err)
	}

	return mapping, nil
}
