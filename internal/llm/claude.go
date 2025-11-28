package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/fortebank/ai-code-review-assistant/internal/prompts"
)

const (
	claudeAPIURL  = "https://api.anthropic.com/v1/messages"
	claudeVersion = "2023-06-01"
)

// ClaudeClient implements the LLM Client interface for Anthropic Claude
type ClaudeClient struct {
	apiKey      string
	model       string
	temperature float64
	maxTokens   int
	httpClient  *http.Client
}

// NewClaudeClient creates a new Claude API client
func NewClaudeClient(cfg Config) (*ClaudeClient, error) {
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("Claude API key is required")
	}

	return &ClaudeClient{
		apiKey:      cfg.APIKey,
		model:       getClaudeModel(cfg.Model),
		temperature: float64(cfg.Temperature),
		maxTokens:   cfg.MaxTokens,
		httpClient: &http.Client{
			Timeout: 120 * time.Second,
		},
	}, nil
}

// getClaudeModel returns the appropriate Claude model name
func getClaudeModel(model string) string {
	if model == "" {
		return "claude-3-5-sonnet-20241022" // Latest Claude 3.5 Sonnet
	}
	return model
}

// ClaudeRequest represents the request structure for Claude API
type ClaudeRequest struct {
	Model       string          `json:"model"`
	MaxTokens   int             `json:"max_tokens"`
	Temperature float64         `json:"temperature,omitempty"`
	System      string          `json:"system,omitempty"`
	Messages    []ClaudeMessage `json:"messages"`
}

// ClaudeMessage represents a message in the conversation
type ClaudeMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ClaudeResponse represents the response from Claude API
type ClaudeResponse struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Role    string `json:"role"`
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	Model      string `json:"model"`
	StopReason string `json:"stop_reason"`
	Usage      Usage  `json:"usage"`
}

// Usage tracks token usage
type Usage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

// GenerateReview generates a code review using Claude
func (c *ClaudeClient) GenerateReview(ctx context.Context, request ReviewRequest) (*ReviewResponse, error) {
	// Build the prompt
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

	// Create Claude request
	claudeReq := ClaudeRequest{
		Model:       c.model,
		MaxTokens:   c.maxTokens,
		Temperature: c.temperature,
		System:      prompts.SystemPrompt,
		Messages: []ClaudeMessage{
			{
				Role:    "user",
				Content: userPrompt,
			},
		},
	}

	// Call Claude API
	responseText, err := c.callClaudeAPI(ctx, claudeReq)
	if err != nil {
		return nil, fmt.Errorf("Claude API call failed: %w", err)
	}

	// Parse JSON response
	reviewResponse, err := c.parseReviewResponse(responseText)
	if err != nil {
		return nil, fmt.Errorf("failed to parse review response: %w", err)
	}

	return reviewResponse, nil
}

// AnalyzeCode performs general code analysis
func (c *ClaudeClient) AnalyzeCode(ctx context.Context, code string, language string) (*AnalysisResponse, error) {
	prompt := fmt.Sprintf(`Analyze this %s code for potential issues:

%s

Provide a structured analysis of:
1. Security vulnerabilities
2. Performance concerns
3. Code quality issues

Return as JSON with this structure:
{
  "issues": [{"type": "security|performance|quality", "description": "...", "line": 0, "severity": "critical|warning|info"}],
  "suggestions": ["..."]
}`, language, code)

	claudeReq := ClaudeRequest{
		Model:       c.model,
		MaxTokens:   c.maxTokens,
		Temperature: c.temperature,
		Messages: []ClaudeMessage{
			{
				Role:    "user",
				Content: prompt,
			},
		},
	}

	responseText, err := c.callClaudeAPI(ctx, claudeReq)
	if err != nil {
		return nil, fmt.Errorf("Claude API call failed: %w", err)
	}

	// Parse analysis response
	var analysis AnalysisResponse
	if err := json.Unmarshal([]byte(responseText), &analysis); err != nil {
		// If JSON parsing fails, create a basic response
		return &AnalysisResponse{
			Issues:      []Issue{},
			Suggestions: []string{responseText},
		}, nil
	}

	return &analysis, nil
}

// callClaudeAPI makes the actual HTTP request to Claude API
func (c *ClaudeClient) callClaudeAPI(ctx context.Context, request ClaudeRequest) (string, error) {
	// Marshal request
	body, err := json.Marshal(request)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request
	req, err := http.NewRequestWithContext(ctx, "POST", claudeAPIURL, bytes.NewBuffer(body))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", c.apiKey)
	req.Header.Set("anthropic-version", claudeVersion)

	// Make request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	// Read response
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	// Check status code
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(respBody))
	}

	// Parse Claude response
	var claudeResp ClaudeResponse
	if err := json.Unmarshal(respBody, &claudeResp); err != nil {
		return "", fmt.Errorf("failed to unmarshal response: %w", err)
	}

	// Extract text from response
	if len(claudeResp.Content) == 0 {
		return "", fmt.Errorf("empty response from Claude")
	}

	return claudeResp.Content[0].Text, nil
}

// parseReviewResponse parses the JSON review response from Claude
func (c *ClaudeClient) parseReviewResponse(responseText string) (*ReviewResponse, error) {
	// Try to extract JSON from markdown code blocks if present
	responseText = extractJSONFromMarkdown(responseText)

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
		Highlights struct {
			GoodPractices []string `json:"good_practices,omitempty"`
			Concerns      []string `json:"concerns,omitempty"`
		} `json:"highlights,omitempty"`
	}

	if err := json.Unmarshal([]byte(responseText), &rawResponse); err != nil {
		return nil, fmt.Errorf("JSON parsing error: %w\nResponse: %s", err, responseText)
	}

	// Convert to our response format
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
	default:
		response.Suggestion = SuggestionNeedsFixes
		response.Severity = SeverityWarning
	}

	// Convert comments
	for i, c := range rawResponse.Comments {
		comment := Comment{
			Line:     c.Line,
			Message:  c.Message,
			Category: c.Category,
		}

		if c.Suggestion != "" {
			comment.Suggestion = c.Suggestion
		}

		// Parse severity
		switch c.Severity {
		case "critical":
			comment.Severity = SeverityCritical
		case "warning":
			comment.Severity = SeverityWarning
		case "info":
			comment.Severity = SeverityInfo
		default:
			comment.Severity = SeverityInfo
		}

		response.Comments[i] = comment
	}

	return response, nil
}

// extractJSONFromMarkdown extracts JSON from markdown code blocks
func extractJSONFromMarkdown(text string) string {
	// Look for ```json ... ``` blocks
	start := bytes.Index([]byte(text), []byte("```json"))
	if start == -1 {
		start = bytes.Index([]byte(text), []byte("```"))
	}

	if start != -1 {
		end := bytes.Index([]byte(text[start+3:]), []byte("```"))
		if end != -1 {
			jsonStart := start + 3
			// Skip to newline after ```json
			for jsonStart < len(text) && text[jsonStart] != '\n' {
				jsonStart++
			}
			return text[jsonStart+1 : start+3+end]
		}
	}

	return text
}
