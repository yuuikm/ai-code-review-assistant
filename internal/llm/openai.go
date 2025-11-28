package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/fortebank/ai-code-review-assistant/internal/prompts"
	openai "github.com/sashabaranov/go-openai"
)

// OpenAIClient implements the LLM Client interface for OpenAI
type OpenAIClient struct {
	client      *openai.Client
	model       string
	temperature float32
	maxTokens   int
}

// NewOpenAIClient creates a new OpenAI client (also works with DeepSeek, Groq, etc.)
func NewOpenAIClient(cfg Config) (Client, error) {
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("OpenAI API key is required")
	}

	config := openai.DefaultConfig(cfg.APIKey)

	// Support for custom base URLs (DeepSeek, Groq, etc.)
	if cfg.BaseURL != "" {
		config.BaseURL = cfg.BaseURL
		log.Printf("Using custom LLM base URL: %s", cfg.BaseURL)
	}

	client := openai.NewClientWithConfig(config)

	return &OpenAIClient{
		client:      client,
		model:       cfg.Model,
		temperature: cfg.Temperature,
		maxTokens:   cfg.MaxTokens,
	}, nil
}

// GenerateReview generates a code review using OpenAI
func (o *OpenAIClient) GenerateReview(ctx context.Context, request ReviewRequest) (*ReviewResponse, error) {
	// Build prompt
	promptCtx := prompts.MRContext{
		Title:       request.Description,
		Description: request.Context,
		Diff:        request.Diff,
		Language:    request.Language,
	}

	userPrompt := prompts.BuildReviewPrompt(promptCtx)

	// Add language-specific guidelines
	if guidelines := prompts.GetLanguageSpecificGuidelines(request.Language); guidelines != "" {
		userPrompt += "\n\n" + guidelines
	}

	// Create chat completion request
	resp, err := o.client.CreateChatCompletion(
		ctx,
		openai.ChatCompletionRequest{
			Model:       o.model,
			Temperature: o.temperature,
			MaxTokens:   o.maxTokens,
			Messages: []openai.ChatCompletionMessage{
				{
					Role:    openai.ChatMessageRoleSystem,
					Content: prompts.SystemPrompt,
				},
				{
					Role:    openai.ChatMessageRoleUser,
					Content: userPrompt,
				},
			},
			ResponseFormat: &openai.ChatCompletionResponseFormat{
				Type: openai.ChatCompletionResponseFormatTypeJSONObject,
			},
		},
	)

	if err != nil {
		return nil, fmt.Errorf("OpenAI API call failed: %w", err)
	}

	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("no response from OpenAI")
	}

	responseText := resp.Choices[0].Message.Content

	// Parse the response
	return parseOpenAIReviewResponse(responseText)
}

// AnalyzeCode performs code analysis using OpenAI
func (o *OpenAIClient) AnalyzeCode(ctx context.Context, code string, language string) (*AnalysisResponse, error) {
	prompt := fmt.Sprintf(`Analyze this %s code for potential issues and provide structured feedback.`, language)

	resp, err := o.client.CreateChatCompletion(
		ctx,
		openai.ChatCompletionRequest{
			Model: o.model,
			Messages: []openai.ChatCompletionMessage{
				{
					Role:    openai.ChatMessageRoleUser,
					Content: prompt + "\n\n" + code,
				},
			},
		},
	)

	if err != nil {
		return nil, fmt.Errorf("OpenAI API call failed: %w", err)
	}

	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("no response from OpenAI")
	}

	return &AnalysisResponse{
		Suggestions: []string{resp.Choices[0].Message.Content},
	}, nil
}

// parseOpenAIReviewResponse parses OpenAI's JSON response
func parseOpenAIReviewResponse(responseText string) (*ReviewResponse, error) {
	var rawResponse struct {
		Summary    string  `json:"summary"`
		Verdict    string  `json:"verdict"`
		Confidence float64 `json:"confidence"`
		Comments   []struct {
			File       string `json:"file"`
			Line       int    `json:"line"`
			Severity   string `json:"severity"`
			Category   string `json:"category"`
			Message    string `json:"message"`
			Suggestion string `json:"suggestion,omitempty"`
		} `json:"comments"`
	}

	if err := json.Unmarshal([]byte(responseText), &rawResponse); err != nil {
		return nil, fmt.Errorf("JSON parsing error: %w", err)
	}

	response := &ReviewResponse{
		Summary:    rawResponse.Summary,
		Confidence: rawResponse.Confidence,
		Comments:   make([]Comment, len(rawResponse.Comments)),
	}

	// Parse verdict
	switch rawResponse.Verdict {
	case "merge":
		response.Suggestion = SuggestionMerge
		response.Severity = SeverityInfo
	case "needs_fixes":
		response.Suggestion = SuggestionNeedsFixes
		response.Severity = SeverityWarning
	case "reject":
		response.Suggestion = SuggestionReject
		response.Severity = SeverityCritical
	}

	// Convert comments
	for i, c := range rawResponse.Comments {
		comment := Comment{
			Line:       c.Line,
			Message:    c.Message,
			Category:   c.Category,
			Suggestion: c.Suggestion,
			FilePath:   c.File,
		}

		switch c.Severity {
		case "critical":
			comment.Severity = SeverityCritical
		case "warning":
			comment.Severity = SeverityWarning
		default:
			comment.Severity = SeverityInfo
		}

		response.Comments[i] = comment
	}

	return response, nil
}
