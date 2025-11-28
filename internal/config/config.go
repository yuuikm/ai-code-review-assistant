package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config holds all configuration for the application
type Config struct {
	GitLab GitLabConfig
	LLM    LLMConfig
	Server ServerConfig
	Review ReviewConfig
	Log    LogConfig
}

// GitLabConfig holds GitLab-specific configuration
type GitLabConfig struct {
	URL           string
	Token         string
	WebhookSecret string
}

// LLMConfig holds LLM provider configuration
type LLMConfig struct {
	Provider    string
	APIKey      string
	Model       string
	BaseURL     string // For custom endpoints like DeepSeek
	Temperature float32
	MaxTokens   int
}

// ServerConfig holds HTTP server configuration
type ServerConfig struct {
	Host         string
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

// ReviewConfig holds code review configuration
type ReviewConfig struct {
	MaxComments    int
	MinConfidence  float64
	Languages      string
	WorkerPoolSize int
	RequestTimeout time.Duration
}

// LogConfig holds logging configuration
type LogConfig struct {
	Level  string
	Format string
}

// Load reads configuration from environment variables
func Load() (*Config, error) {
	tempStr := getEnv("LLM_TEMPERATURE", "0.3")
	temp, _ := strconv.ParseFloat(tempStr, 32)

	cfg := &Config{
		GitLab: GitLabConfig{
			URL:           getEnv("GITLAB_URL", "https://gitlab.com"),
			Token:         getEnv("GITLAB_TOKEN", ""),
			WebhookSecret: getEnv("GITLAB_WEBHOOK_SECRET", ""),
		},
		LLM: LLMConfig{
			Provider:    getEnv("LLM_PROVIDER", "openai"),
			APIKey:      getEnv("LLM_API_KEY", ""),
			Model:       getEnv("LLM_MODEL", "gpt-3.5-turbo"),
			BaseURL:     getEnv("LLM_BASE_URL", ""), // Optional: for DeepSeek, Groq, etc.
			Temperature: float32(temp),
			MaxTokens:   getEnvInt("LLM_MAX_TOKENS", 4096),
		},
		Server: ServerConfig{
			Host:         getEnv("SERVER_HOST", "0.0.0.0"),
			Port:         getEnv("SERVER_PORT", "8080"),
			ReadTimeout:  getEnvDuration("SERVER_READ_TIMEOUT", 30*time.Second),
			WriteTimeout: getEnvDuration("SERVER_WRITE_TIMEOUT", 30*time.Second),
		},
		Review: ReviewConfig{
			MaxComments:    getEnvInt("REVIEW_MAX_COMMENTS", 20),
			MinConfidence:  getEnvFloat("REVIEW_MIN_CONFIDENCE", 0.7),
			Languages:      getEnv("REVIEW_LANGUAGES", "go,python,javascript,typescript"),
			WorkerPoolSize: getEnvInt("WORKER_POOL_SIZE", 5),
			RequestTimeout: getEnvDuration("REQUEST_TIMEOUT", 300*time.Second),
		},
		Log: LogConfig{
			Level:  getEnv("LOG_LEVEL", "info"),
			Format: getEnv("LOG_FORMAT", "json"),
		},
	}

	// Validate required configuration
	if cfg.GitLab.Token == "" {
		return nil, fmt.Errorf("GITLAB_TOKEN is required")
	}
	if cfg.LLM.APIKey == "" {
		return nil, fmt.Errorf("LLM_API_KEY is required")
	}

	return cfg, nil
}

// Helper functions
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvFloat(key string, defaultValue float64) float64 {
	if value := os.Getenv(key); value != "" {
		if floatValue, err := strconv.ParseFloat(value, 64); err == nil {
			return floatValue
		}
	}
	return defaultValue
}

func getEnvDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}
