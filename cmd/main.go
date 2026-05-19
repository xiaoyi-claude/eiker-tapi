package main

import (
	"context"
	"log"
	"os"

	dapr "github.com/dapr/go-sdk/client"
	"github.com/eiker/eiker-tapi/internal/config"
	"github.com/eiker/eiker-tapi/internal/deepseek"
)

func main() {
	ctx := context.Background()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	daprClient, err := dapr.NewClient()
	if err != nil {
		log.Fatalf("Failed to create Dapr client: %v", err)
	}
	defer daprClient.Close()

	apiKey, err := daprClient.GetSecret(ctx, cfg.SecretStoreName, "deepseek-api-key", nil)
	if err != nil {
		log.Fatalf("Failed to get DeepSeek API key from secret store: %v", err)
	}

	deepseekClient := deepseek.NewClient(apiKey["deepseek-api-key"], cfg.DeepSeekBaseURL)

	messages := []deepseek.Message{
		{Role: "user", Content: "Hello, DeepSeek!"},
	}

	resp, err := deepseekClient.Chat(ctx, cfg.DeepSeekModel, messages)
	if err != nil {
		log.Fatalf("Failed to call DeepSeek API: %v", err)
	}

	log.Printf("DeepSeek response: %s", resp.Choices[0].Message.Content)
	os.Exit(0)
}
