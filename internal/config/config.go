package config

import (
	"os"
)

type Config struct {
	SecretStoreName  string
	DeepSeekBaseURL  string
	DeepSeekModel    string
}

func Load() (*Config, error) {
	return &Config{
		SecretStoreName:  getEnv("SECRET_STORE_NAME", "eiker-secrets"),
		DeepSeekBaseURL:  getEnv("DEEPSEEK_BASE_URL", "https://api.deepseek.com"),
		DeepSeekModel:    getEnv("DEEPSEEK_MODEL", "deepseek-chat"),
	}, nil
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
