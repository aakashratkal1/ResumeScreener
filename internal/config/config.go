package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config holds all application configuration loaded from environment variables.
type Config struct {
	// Server
	ServerPort string

	// Logging
	LogLevel string

	// LLM Provider
	LLMProvider              string
	ClaudeCodeCLIPath        string
	OpenAIAPIKey             string
	AnthropicAPIKey          string
	GeminiAPIKey             string
	LLMTimeoutSeconds        int
	PDFExtractionTimeoutSecs int

	// File paths
	RequirementsDir string
	MappingFile     string
	LogsDir         string

	// Slack (Phase 2 - optional)
	SlackBotToken      string
	SlackSigningSecret string
	SlackAppID         string
	SlackWebhookPath   string
}

// ValidLLMProviders lists accepted values for LLM_PROVIDER.
var ValidLLMProviders = []string{"claude-code", "openai", "anthropic", "gemini"}

// Load reads configuration from environment variables.
// It does not read .env files; use a tool like godotenv before calling Load if needed.
func Load() (*Config, error) {
	cfg := &Config{
		ServerPort:               getEnv("SERVER_PORT", "8080"),
		LogLevel:                 getEnv("LOG_LEVEL", "info"),
		LLMProvider:              getEnv("LLM_PROVIDER", "claude-code"),
		ClaudeCodeCLIPath:        getEnv("CLAUDE_CODE_CLI_PATH", "claude"),
		OpenAIAPIKey:             os.Getenv("OPENAI_API_KEY"),
		AnthropicAPIKey:          os.Getenv("ANTHROPIC_API_KEY"),
		GeminiAPIKey:             os.Getenv("GEMINI_API_KEY"),
		RequirementsDir:          getEnv("REQUIREMENTS_DIR", "./open-positions"),
		MappingFile:              getEnv("MAPPING_FILE", "./channel-position-mapping.json"),
		LogsDir:                  getEnv("LOGS_DIR", "./logs"),
		SlackBotToken:            os.Getenv("SLACK_BOT_TOKEN"),
		SlackSigningSecret:       os.Getenv("SLACK_SIGNING_SECRET"),
		SlackAppID:               os.Getenv("SLACK_APP_ID"),
		SlackWebhookPath:         getEnv("SLACK_WEBHOOK_PATH", "/slack/events"),
	}

	var err error
	cfg.LLMTimeoutSeconds, err = getEnvInt("LLM_TIMEOUT_SECONDS", 30)
	if err != nil {
		return nil, fmt.Errorf("invalid LLM_TIMEOUT_SECONDS: %w", err)
	}
	cfg.PDFExtractionTimeoutSecs, err = getEnvInt("PDF_EXTRACTION_TIMEOUT_SECONDS", 5)
	if err != nil {
		return nil, fmt.Errorf("invalid PDF_EXTRACTION_TIMEOUT_SECONDS: %w", err)
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

// SlackEnabled returns true when Slack credentials are configured.
func (c *Config) SlackEnabled() bool {
	return c.SlackBotToken != "" && c.SlackSigningSecret != ""
}

func (c *Config) validate() error {
	if !contains(ValidLLMProviders, c.LLMProvider) {
		return fmt.Errorf("invalid LLM_PROVIDER %q: must be one of %s",
			c.LLMProvider, strings.Join(ValidLLMProviders, ", "))
	}
	return nil
}

// getEnv returns the environment variable value or a fallback default.
func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}

// getEnvInt parses an integer environment variable with a default.
func getEnvInt(key string, defaultVal int) (int, error) {
	v := os.Getenv(key)
	if v == "" {
		return defaultVal, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, err
	}
	return n, nil
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
