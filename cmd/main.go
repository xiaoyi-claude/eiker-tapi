package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	dapr "github.com/dapr/go-sdk/client"
	"github.com/eiker/eiker-tapi/internal/config"
	"github.com/eiker/eiker-tapi/internal/deepseek"
	"github.com/eiker/eiker-tapi/internal/knowledgebase"
)

func main() {
	mode := flag.String("mode", "test", "运行模式: test 或 chat")
	kbPath := flag.String("kb", "./knowledgebase", "知识库目录路径")
	flag.Parse()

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

	switch *mode {
	case "test":
		runTest(ctx, deepseekClient, cfg)
	case "chat":
		runChat(ctx, deepseekClient, cfg, *kbPath)
	default:
		log.Fatalf("Unknown mode: %s, use 'test' or 'chat'", *mode)
	}
}

func runTest(ctx context.Context, client *deepseek.Client, cfg *config.Config) {
	messages := []deepseek.Message{
		{Role: "user", Content: "Hello, DeepSeek!"},
	}

	resp, err := client.Chat(ctx, cfg.DeepSeekModel, messages)
	if err != nil {
		log.Fatalf("Failed to call DeepSeek API: %v", err)
	}

	log.Printf("DeepSeek response: %s", resp.Choices[0].Message.Content)
}

func runChat(ctx context.Context, client *deepseek.Client, cfg *config.Config, kbPath string) {
	kb, err := knowledgebase.LoadFromDir(kbPath)
	if err != nil {
		log.Printf("Warning: Failed to load knowledgebase from %s: %v", kbPath, err)
		log.Println("Running in chat mode without knowledge base.")
		kb = &knowledgebase.KnowledgeBase{}
	} else {
		log.Printf("Loaded %d documents from knowledge base", len(kb.Documents))
	}

	fmt.Println("\n=== Eiker AI 智能客服 ===")
	fmt.Println("输入 'exit' 或 'quit' 退出")
	fmt.Println("========================\n")

	reader := bufio.NewReader(os.Stdin)
	var conversationHistory []deepseek.Message

	for {
		fmt.Print("你: ")
		input, err := reader.ReadString('\n')
		if err != nil {
			log.Printf("Failed to read input: %v", err)
			continue
		}

		input = strings.TrimSpace(input)

		if input == "exit" || input == "quit" {
			fmt.Println("再见！")
			break
		}

		if input == "" {
			continue
		}

		context := kb.GetCombinedContext(input, 3000)

		var messages []deepseek.Message

		if context != "" {
			systemPrompt := fmt.Sprintf(
				"你是一个专业的智能客服助手。请根据以下知识库内容回答用户的问题。"+
					"如果知识库中没有相关信息，请诚实地说明你不知道。\n\n知识库内容:\n%s",
				context,
			)
			messages = append(messages, deepseek.Message{Role: "system", Content: systemPrompt})
		}

		messages = append(messages, conversationHistory...)
		messages = append(messages, deepseek.Message{Role: "user", Content: input})

		if len(messages) > 20 {
			messages = messages[len(messages)-20:]
		}

		fmt.Print("AI: ")

		resp, err := client.Chat(ctx, cfg.DeepSeekModel, messages)
		if err != nil {
			fmt.Printf("抱歉，发生了错误: %v\n", err)
			continue
		}

		aiResponse := resp.Choices[0].Message.Content
		fmt.Println(aiResponse)
		fmt.Println()

		conversationHistory = append(conversationHistory,
			deepseek.Message{Role: "user", Content: input},
			deepseek.Message{Role: "assistant", Content: aiResponse},
		)

		if len(conversationHistory) > 10 {
			conversationHistory = conversationHistory[len(conversationHistory)-10:]
		}
	}
}
