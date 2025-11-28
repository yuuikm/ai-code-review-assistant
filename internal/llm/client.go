package llm

import (
	"context"
	"fmt"
)

// Provider represents an LLM provider type
type Provider string

const (
	ProviderOpenAI Provider = "openai"
	ProviderClaude Provider = "claude"
	ProviderLocal  Provider = "local"
)

// Client interface for LLM interactions
type Client interface {
	// GenerateReview generates a code review based on the provided context
	GenerateReview(ctx context.Context, request ReviewRequest) (*ReviewResponse, error)

	// AnalyzeCode analyzes code for potential issues
	AnalyzeCode(ctx context.Context, code string, language string) (*AnalysisResponse, error)
}

// Config holds LLM client configuration
type Config struct {
	Provider    Provider
	APIKey      string
	Model       string
	BaseURL     string // Optional: for DeepSeek, Groq, etc.
	Temperature float32
	MaxTokens   int
}

// ReviewRequest represents a request for code review
type ReviewRequest struct {
	Diff         string
	Description  string
	Language     string
	FilePath     string
	Context      string
	PreviousCode string
}

// ReviewResponse represents the LLM's review response
type ReviewResponse struct {
	Summary    string
	Comments   []Comment
	Severity   Severity
	Confidence float64
	Suggestion Suggestion
}

// Comment represents a single review comment
type Comment struct {
	Line       int
	Message    string
	Severity   Severity
	Category   string
	Suggestion string
	FilePath   string
}

// Severity represents the severity level of an issue
type Severity string

const (
	SeverityInfo     Severity = "info"
	SeverityWarning  Severity = "warning"
	SeverityCritical Severity = "critical"
)

// Suggestion represents the final recommendation
type Suggestion string

const (
	SuggestionMerge      Suggestion = "merge"
	SuggestionNeedsFixes Suggestion = "needs_fixes"
	SuggestionReject     Suggestion = "reject"
)

// AnalysisResponse represents code analysis results
type AnalysisResponse struct {
	Issues      []Issue
	Metrics     CodeMetrics
	Suggestions []string
}

// Issue represents a code issue
type Issue struct {
	Type        string
	Description string
	Line        int
	Severity    Severity
}

// CodeMetrics represents code quality metrics
type CodeMetrics struct {
	Complexity      int
	Maintainability float64
	TestCoverage    float64
}

// NewClient creates a new LLM client based on provider
func NewClient(cfg Config) (Client, error) {
	switch cfg.Provider {
	case ProviderOpenAI:
		return NewOpenAIClient(cfg)
	case ProviderClaude:
		return NewClaudeClient(cfg)
	case ProviderLocal:
		return newLocalClient(cfg)
	default:
		// Default to Claude as it's best for code review
		return NewClaudeClient(cfg)
	}
}

// newLocalClient creates a local model client (future implementation)
func newLocalClient(cfg Config) (Client, error) {
	// TODO: Implement local model client (e.g., Ollama)
	return nil, fmt.Errorf("Local client not yet implemented")
}
