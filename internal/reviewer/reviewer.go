package reviewer

import (
	"context"
	"fmt"

	"github.com/fortebank/ai-code-review-assistant/internal/analyzer"
	"github.com/fortebank/ai-code-review-assistant/internal/llm"
)

// Reviewer orchestrates the code review process
type Reviewer struct {
	analyzer *analyzer.Analyzer
	llm      llm.Client
	config   Config
}

// Config holds reviewer configuration
type Config struct {
	MaxComments   int
	MinConfidence float64
}

// NewReviewer creates a new code reviewer
func NewReviewer(analyzer *analyzer.Analyzer, llmClient llm.Client, cfg Config) *Reviewer {
	return &Reviewer{
		analyzer: analyzer,
		llm:      llmClient,
		config:   cfg,
	}
}

// ReviewRequest represents a code review request
type ReviewRequest struct {
	ProjectID   int
	MergeRequestID int
	Diff        string
	Description string
	Title       string
}

// ReviewResult represents the final review result
type ReviewResult struct {
	Summary     string
	Comments    []ReviewComment
	Labels      []string
	Suggestion  llm.Suggestion
	Confidence  float64
}

// ReviewComment represents a comment to be posted
type ReviewComment struct {
	FilePath string
	Line     int
	Message  string
	Category string
}

// Review performs a complete code review
func (r *Reviewer) Review(ctx context.Context, req ReviewRequest) (*ReviewResult, error) {
	// Step 1: Analyze the diff
	analysisResult, err := r.analyzer.AnalyzeDiff(req.Diff)
	if err != nil {
		return nil, fmt.Errorf("failed to analyze diff: %w", err)
	}

	// Step 2: Generate LLM-based review for each change
	allComments := make([]ReviewComment, 0)
	
	for _, change := range analysisResult.Changes {
		if !r.analyzer.IsSupportedLanguage(change.Language) {
			continue
		}

		llmRequest := llm.ReviewRequest{
			Diff:        change.Diff,
			Description: req.Description,
			Language:    change.Language,
			FilePath:    change.FilePath,
		}

		llmResponse, err := r.llm.GenerateReview(ctx, llmRequest)
		if err != nil {
			// Log error but continue with other files
			continue
		}

		// Filter by confidence threshold
		if llmResponse.Confidence < r.config.MinConfidence {
			continue
		}

		// Convert LLM comments to review comments
		for _, comment := range llmResponse.Comments {
			allComments = append(allComments, ReviewComment{
				FilePath: change.FilePath,
				Line:     comment.Line,
				Message:  comment.Message,
				Category: comment.Category,
			})
		}

		// Limit number of comments
		if len(allComments) >= r.config.MaxComments {
			break
		}
	}

	// Step 3: Generate summary and final recommendation
	summary := r.generateSummary(analysisResult, allComments)
	suggestion := r.determineSuggestion(allComments)
	labels := r.determineLabels(suggestion)

	return &ReviewResult{
		Summary:    summary,
		Comments:   allComments,
		Labels:     labels,
		Suggestion: suggestion,
		Confidence: 0.85, // TODO: Calculate actual confidence
	}, nil
}

// generateSummary creates a summary of the review
func (r *Reviewer) generateSummary(analysis *analyzer.AnalysisResult, comments []ReviewComment) string {
	// TODO: Use LLM to generate a comprehensive summary
	return fmt.Sprintf(
		"Analyzed %d files with %d lines added and %d lines removed. Found %d potential issues.",
		analysis.FilesChanged,
		analysis.TotalAdded,
		analysis.TotalRemoved,
		len(comments),
	)
}

// determineSuggestion determines the final merge suggestion
func (r *Reviewer) determineSuggestion(comments []ReviewComment) llm.Suggestion {
	if len(comments) == 0 {
		return llm.SuggestionMerge
	}

	// Count critical issues
	criticalCount := 0
	for _, comment := range comments {
		if comment.Category == "critical" || comment.Category == "security" {
			criticalCount++
		}
	}

	if criticalCount > 0 {
		return llm.SuggestionReject
	} else if len(comments) > 5 {
		return llm.SuggestionNeedsFixes
	}

	return llm.SuggestionMerge
}

// determineLabels determines which labels to apply
func (r *Reviewer) determineLabels(suggestion llm.Suggestion) []string {
	switch suggestion {
	case llm.SuggestionMerge:
		return []string{"ready-for-merge"}
	case llm.SuggestionNeedsFixes:
		return []string{"changes-requested"}
	case llm.SuggestionReject:
		return []string{"needs-review", "critical-issues"}
	default:
		return []string{"needs-review"}
	}
}
