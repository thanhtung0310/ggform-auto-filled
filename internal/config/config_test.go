package config

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad(t *testing.T) {
	os.Setenv("GOOGLE_FORM_URL", "https://example.com/form")
	os.Setenv("EXCEL_FILE_PATH", "./test.xlsx")
	os.Setenv("SHEET_NAME", "TestSheet")
	os.Setenv("DELAY_BETWEEN_SUBMISSIONS_MS", "2000")
	os.Setenv("MAX_RETRIES", "5")
	os.Setenv("LOG_LEVEL", "debug")

	defer func() {
		os.Unsetenv("GOOGLE_FORM_URL")
		os.Unsetenv("EXCEL_FILE_PATH")
		os.Unsetenv("SHEET_NAME")
		os.Unsetenv("DELAY_BETWEEN_SUBMISSIONS_MS")
		os.Unsetenv("MAX_RETRIES")
		os.Unsetenv("LOG_LEVEL")
	}()

	cfg, err := Load()
	require.NoError(t, err)

	assert.Equal(t, "https://example.com/form", cfg.GoogleFormURL)
	assert.Equal(t, "./test.xlsx", cfg.ExcelFilePath)
	assert.Equal(t, "TestSheet", cfg.SheetName)
	assert.Equal(t, 2000*time.Millisecond, cfg.DelayBetweenSubmissions)
	assert.Equal(t, 5, cfg.MaxRetries)
	assert.Equal(t, "debug", cfg.LogLevel)
}

func TestLoad_Defaults(t *testing.T) {
	os.Unsetenv("GOOGLE_FORM_URL")
	os.Unsetenv("EXCEL_FILE_PATH")
	os.Unsetenv("SHEET_NAME")
	os.Unsetenv("DELAY_BETWEEN_SUBMISSIONS_MS")
	os.Unsetenv("MAX_RETRIES")

	cfg, err := Load()
	require.NoError(t, err)

	assert.Equal(t, "", cfg.GoogleFormURL)
	assert.Equal(t, "./data/answers.xlsx", cfg.ExcelFilePath)
	assert.Equal(t, "Sheet1", cfg.SheetName)
	assert.Equal(t, 1000*time.Millisecond, cfg.DelayBetweenSubmissions)
	assert.Equal(t, 3, cfg.MaxRetries)
	assert.Equal(t, "info", cfg.LogLevel)
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name      string
		config    *Config
		wantError bool
	}{
		{
			name: "valid config",
			config: &Config{
				GoogleFormURL: "https://example.com/form",
				ExcelFilePath: "./test.xlsx",
			},
			wantError: false,
		},
		{
			name: "missing form URL",
			config: &Config{
				GoogleFormURL: "",
				ExcelFilePath: "./test.xlsx",
			},
			wantError: true,
		},
		{
			name: "missing Excel file path",
			config: &Config{
				GoogleFormURL: "https://example.com/form",
				ExcelFilePath: "",
			},
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if tt.wantError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestConfigError(t *testing.T) {
	err := newConfigError("test error message")
	assert.Equal(t, "configuration error: test error message", err.Error())
}
