package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	dapr "github.com/dapr/go-sdk/client"
	"github.com/eiker/eiker-tapi/internal/config"
	"github.com/eiker/eiker-tapi/internal/deepseek"
	"github.com/eiker/eiker-tapi/internal/knowledgebase"
	"github.com/eiker/eiker-tapi/internal/session"
)

const (
	maxRequestBodyBytes = 1 << 20
	maxMessageLength    = 4096
)

type ChatRequest struct {
	SessionID string `json:"sessionId"`
	Message   string `json:"message"`
	Stream    bool   `json:"stream"`
}

type ChatResponse struct {
	SessionID string `json:"sessionId"`
	Message   string `json:"message"`
}

func main() {
	if err := run(); err != nil {
		log.Printf("Error: %v", err)
		os.Exit(1)
	}
}

func run() error {
	mode := flag.String("mode", "test", "运行模式: test, chat, server")
	kbPath := flag.String("kb", "./knowledgebase", "知识库目录路径")
	addr := flag.String("addr", ":8080", "HTTP 服务监听地址")
	flag.Parse()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	daprClient, err := dapr.NewClient()
	if err != nil {
		return fmt.Errorf("failed to create Dapr client: %w", err)
	}
	defer daprClient.Close()

	apiKey, err := daprClient.GetSecret(ctx, cfg.SecretStoreName, "deepseek-api-key", nil)
	if err != nil {
		return fmt.Errorf("failed to get DeepSeek API key from secret store: %w", err)
	}

	deepseekClient := deepseek.NewClient(apiKey["deepseek-api-key"], cfg.DeepSeekBaseURL)

	sessionManager := session.NewManager()
	go func() {
		ticker := time.NewTicker(10 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			sessionManager.CleanupExpired()
		}
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	switch *mode {
	case "test":
		return runTest(ctx, deepseekClient, cfg)
	case "chat":
		kb, err := knowledgebase.LoadFromDir(*kbPath)
		if err != nil {
			log.Printf("Warning: Failed to load knowledgebase from %s: %v", *kbPath, err)
			log.Println("Running in chat mode without knowledge base.")
		} else {
			kb.StartHotReload(30 * time.Second)
			defer kb.StopHotReload()
			log.Printf("Loaded %d documents from knowledge base", len(kb.Documents))
		}
		return runChat(ctx, deepseekClient, cfg, kb, sessionManager)
	case "server":
		kb, err := knowledgebase.LoadFromDir(*kbPath)
		if err != nil {
			log.Printf("Warning: Failed to load knowledgebase from %s: %v", *kbPath, err)
			log.Println("Running in server mode without knowledge base.")
		} else {
			kb.StartHotReload(30 * time.Second)
			defer kb.StopHotReload()
			log.Printf("Loaded %d documents from knowledge base", len(kb.Documents))
		}
		return runServer(ctx, cancel, deepseekClient, cfg, kb, sessionManager, *addr, sigChan)
	default:
		return fmt.Errorf("unknown mode: %s, use 'test', 'chat' or 'server'", *mode)
	}
}

func runTest(ctx context.Context, client *deepseek.Client, cfg *config.Config) error {
	messages := []deepseek.Message{
		{Role: "user", Content: "Hello, DeepSeek!"},
	}

	resp, err := client.Chat(ctx, cfg.DeepSeekModel, messages)
	if err != nil {
		return fmt.Errorf("failed to call DeepSeek API: %w", err)
	}

	log.Printf("DeepSeek response: %s", resp.Choices[0].Message.Content)
	return nil
}

func runChat(ctx context.Context, client *deepseek.Client, cfg *config.Config, kb *knowledgebase.KnowledgeBase, sm *session.Manager) error {
	fmt.Println("\n=== Eiker AI 智能客服 ===")
	fmt.Println("输入 'exit' 或 'quit' 退出")
	fmt.Println("输入 'new' 开始新会话")
	fmt.Println("========================\n")

	sess := sm.GetOrCreate("")
	log.Printf("Session ID: %s", sess.ID)

	reader := bufio.NewReader(os.Stdin)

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

		if input == "new" {
			sess = sm.GetOrCreate("")
			fmt.Printf("新会话已创建，Session ID: %s\n", sess.ID)
			continue
		}

		if input == "" {
			continue
		}

		messages := buildMessages(input, sess, kb)
		fmt.Print("AI: ")

		contentChan, errChan := client.ChatStream(ctx, cfg.DeepSeekModel, messages)

		var fullResponse strings.Builder
	streamLoop:
		for {
			select {
			case content, ok := <-contentChan:
				if !ok {
					break streamLoop
				}
				fmt.Print(content)
				fullResponse.WriteString(content)
			case err, ok := <-errChan:
				if ok && err != nil {
					fmt.Printf("\n抱歉，发生了错误: %v\n", err)
					break streamLoop
				}
			}
		}

		fmt.Println()
		fmt.Println()

		sess.AddMessage(deepseek.Message{Role: "user", Content: input})
		sess.AddMessage(deepseek.Message{Role: "assistant", Content: fullResponse.String()})
	}

	return nil
}

func runServer(ctx context.Context, cancel context.CancelFunc, client *deepseek.Client, cfg *config.Config, kb *knowledgebase.KnowledgeBase, sm *session.Manager, addr string, sigChan <-chan os.Signal) error {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/chat", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		limitedBody := http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
		defer limitedBody.Close()

		var req ChatRequest
		if err := json.NewDecoder(limitedBody).Decode(&req); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		req.Message = strings.TrimSpace(req.Message)
		if req.Message == "" {
			http.Error(w, "Message cannot be empty", http.StatusBadRequest)
			return
		}

		if len(req.Message) > maxMessageLength {
			http.Error(w, fmt.Sprintf("Message too long (max %d characters)", maxMessageLength), http.StatusRequestEntityTooLarge)
			return
		}

		sess := sm.GetOrCreate(req.SessionID)
		messages := buildMessages(req.Message, sess, kb)

		if req.Stream {
			handleStreamChat(w, r, client, cfg, messages, sess, req.Message)
		} else {
			handleChat(w, r, client, cfg, messages, sess, req.Message)
		}
	})

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "OK")
	})

	server := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 0,
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		<-sigChan
		log.Println("Shutting down server...")
		cancel()

		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer shutdownCancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("Server shutdown error: %v", err)
		}
	}()

	log.Printf("HTTP server starting on %s", addr)
	log.Printf("Endpoints:")
	log.Printf("  POST /api/chat - Chat API")
	log.Printf("  GET  /health  - Health check")

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("server error: %w", err)
	}

	log.Println("Server stopped gracefully")
	return nil
}

func handleChat(w http.ResponseWriter, r *http.Request, client *deepseek.Client, cfg *config.Config, messages []deepseek.Message, sess *session.Session, userMessage string) {
	resp, err := client.Chat(r.Context(), cfg.DeepSeekModel, messages)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to call DeepSeek API: %v", err), http.StatusInternalServerError)
		return
	}

	aiResponse := resp.Choices[0].Message.Content

	sess.AddMessage(deepseek.Message{Role: "user", Content: userMessage})
	sess.AddMessage(deepseek.Message{Role: "assistant", Content: aiResponse})

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(ChatResponse{
		SessionID: sess.ID,
		Message:   aiResponse,
	}); err != nil {
		log.Printf("Failed to encode response: %v", err)
	}
}

func handleStreamChat(w http.ResponseWriter, r *http.Request, client *deepseek.Client, cfg *config.Config, messages []deepseek.Message, sess *session.Session, userMessage string) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Session-ID", sess.ID)

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming not supported", http.StatusInternalServerError)
		return
	}

	sessionData, _ := json.Marshal(map[string]string{"sessionId": sess.ID})
	fmt.Fprintf(w, "data: %s\n\n", sessionData)
	flusher.Flush()

	contentChan, errChan := client.ChatStream(r.Context(), cfg.DeepSeekModel, messages)

	var fullResponse strings.Builder

	for {
		select {
		case content, ok := <-contentChan:
			if !ok {
				sess.AddMessage(deepseek.Message{Role: "user", Content: userMessage})
				sess.AddMessage(deepseek.Message{Role: "assistant", Content: fullResponse.String()})
				fmt.Fprintf(w, "data: [DONE]\n\n")
				flusher.Flush()
				return
			}
			fullResponse.WriteString(content)
			data, _ := json.Marshal(map[string]string{"content": content})
			fmt.Fprintf(w, "data: %s\n\n", data)
			flusher.Flush()
		case err, ok := <-errChan:
			if ok && err != nil {
				errData, _ := json.Marshal(map[string]string{"error": err.Error()})
				fmt.Fprintf(w, "data: %s\n\n", errData)
				flusher.Flush()
				return
			}
		case <-r.Context().Done():
			return
		}
	}
}

func buildMessages(userInput string, sess *session.Session, kb *knowledgebase.KnowledgeBase) []deepseek.Message {
	var messages []deepseek.Message

	if kb != nil {
		kbContext := kb.GetCombinedContext(userInput, 3000)
		if kbContext != "" {
			systemPrompt := fmt.Sprintf(
				"你是一个专业的智能客服助手。请根据以下知识库内容回答用户的问题。"+
					"如果知识库中没有相关信息，请诚实地说明你不知道。\n\n知识库内容:\n%s",
				kbContext,
			)
			messages = append(messages, deepseek.Message{Role: "system", Content: systemPrompt})
		}
	}

	messages = append(messages, sess.GetHistory()...)
	messages = append(messages, deepseek.Message{Role: "user", Content: userInput})

	return messages
}
