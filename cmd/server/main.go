package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/fortebank/ai-code-review-assistant/internal/analyzer"
	"github.com/fortebank/ai-code-review-assistant/internal/chat"
	"github.com/fortebank/ai-code-review-assistant/internal/config"
	"github.com/fortebank/ai-code-review-assistant/internal/gitlab"
	"github.com/fortebank/ai-code-review-assistant/internal/handler"
	"github.com/fortebank/ai-code-review-assistant/internal/llm"
	"github.com/fortebank/ai-code-review-assistant/internal/metrics"
	"github.com/fortebank/ai-code-review-assistant/internal/reviewer"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not found, using environment variables")
	}

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	log.Printf("Starting AI Code Review Assistant...")
	log.Printf("LLM Provider: %s", cfg.LLM.Provider)
	log.Printf("GitLab URL: %s", cfg.GitLab.URL)

	// Initialize GitLab client
	gitlabClient, err := gitlab.NewClient(cfg.GitLab.URL, cfg.GitLab.Token)
	if err != nil {
		log.Fatalf("Failed to create GitLab client: %v", err)
	}
	log.Printf("✓ GitLab client initialized")

	// Initialize LLM client
	llmCfg := llm.Config{
		Provider:    llm.Provider(cfg.LLM.Provider),
		APIKey:      cfg.LLM.APIKey,
		Model:       cfg.LLM.Model,
		BaseURL:     cfg.LLM.BaseURL, // For DeepSeek, Groq, etc.
		Temperature: cfg.LLM.Temperature,
		MaxTokens:   cfg.LLM.MaxTokens,
	}

	llmClient, err := llm.NewClient(llmCfg)
	if err != nil {
		log.Fatalf("Failed to create LLM client: %v", err)
	}
	log.Printf("✓ LLM client initialized (%s)", cfg.LLM.Provider)

	// Initialize analyzer
	analyzerCfg := analyzer.Config{
		SupportedLanguages: []string{"go", "python", "javascript", "typescript", "java"},
		MaxFilesAnalyzed:   100,
	}
	codeAnalyzer := analyzer.NewAnalyzer(analyzerCfg)
	log.Printf("✓ Code analyzer initialized")

	// Initialize reviewer
	reviewerCfg := reviewer.Config{
		MaxComments:   cfg.Review.MaxComments,
		MinConfidence: cfg.Review.MinConfidence,
	}
	rev := reviewer.NewReviewer(codeAnalyzer, llmClient, reviewerCfg)
	log.Printf("✓ Reviewer initialized")

	// Initialize metrics service
	metricsService := metrics.NewService()
	log.Printf("✓ Metrics service initialized")

	// Initialize chat handler
	botUsername := "ai-code-reviewer" // TODO: Make configurable
	chatHandler := chat.NewHandler(gitlabClient, llmClient, botUsername)
	log.Printf("✓ Chat handler initialized")

	// Initialize HTTP handler
	httpHandler := handler.NewHandler(
		gitlabClient,
		rev,
		chatHandler,
		metricsService,
		cfg.GitLab.WebhookSecret,
	)

	// Setup HTTP server
	mux := http.NewServeMux()

	// Health check endpoint
	mux.HandleFunc("/health", httpHandler.HealthCheck)

	// GitLab webhook endpoint
	mux.HandleFunc("/webhook/gitlab", httpHandler.GitLabWebhook)

	// API endpoints
	mux.HandleFunc("/api/v1/review", httpHandler.ReviewManual)
	mux.HandleFunc("/api/v1/metrics", httpHandler.GetMetrics)

	// CORS middleware for frontend
	corsHandler := enableCORS(mux)

	server := &http.Server{
		Addr:         fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port),
		Handler:      corsHandler,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	// Start server in goroutine
	go func() {
		log.Printf("🚀 Server starting on %s:%s", cfg.Server.Host, cfg.Server.Port)
		log.Printf("📊 Metrics available at http://localhost:%s/api/v1/metrics", cfg.Server.Port)
		log.Printf("🔗 Webhook endpoint: http://localhost:%s/webhook/gitlab", cfg.Server.Port)

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("🛑 Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("✓ Server exited gracefully")
}

// enableCORS adds CORS headers for frontend development
func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
