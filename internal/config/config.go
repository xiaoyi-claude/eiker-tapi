package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	SecretStoreName  string
	DeepSeekBaseURL  string
	DeepSeekModel    string
}

func Load() (*Config, error) {
	cfg := &Config{
		SecretStoreName:  getEnv("SECRET_STORE_NAME", "eiker-secrets"),
		DeepSeekBaseURL:  getEnv("DEEPSEEK_BASE_URL", "https://api.deepseek.com"),
		DeepSeekModel:    getEnv("DEEPSEEK_MODEL", "deepseek-chat"),
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return cfg, nil
}

func (c *Config) Validate() error {
	if strings.TrimSpace(c.SecretStoreName) == "" {
		return fmt.Errorf("SecretStoreName must not be empty")
	}
	if strings.TrimSpace(c.DeepSeekBaseURL) == "" {
		return fmt.Errorf("DeepSeekBaseURL must not be empty")
	}
	if strings.TrimSpace(c.DeepSeekModel) == "" {
		return fmt.Errorf("DeepSeekModel must not be empty")
	}
	return nil
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
