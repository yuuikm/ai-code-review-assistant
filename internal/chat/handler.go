package chat

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/fortebank/ai-code-review-assistant/internal/gitlab"
	"github.com/fortebank/ai-code-review-assistant/internal/llm"
	"github.com/fortebank/ai-code-review-assistant/internal/prompts"
)

// Handler manages interactive chat responses with developers
type Handler struct {
	gitlabClient *gitlab.Client
	llmClient    llm.Client
	botUsername  string
}

// NewHandler creates a new chat handler
func NewHandler(gitlabClient *gitlab.Client, llmClient llm.Client, botUsername string) *Handler {
	return &Handler{
		gitlabClient: gitlabClient,
		llmClient:    llmClient,
		botUsername:  botUsername,
	}
}

// NoteEvent represents a GitLab note (comment) event
type NoteEvent struct {
	ObjectKind string `json:"object_kind"`
	User       struct {
		Name     string `json:"name"`
		Username string `json:"username"`
	} `json:"user"`
	Project struct {
		ID int `json:"id"`
	} `json:"project"`
	MergeRequest struct {
		IID int `json:"iid"`
	} `json:"merge_request"`
	ObjectAttributes struct {
		ID           int    `json:"id"`
		Note         string `json:"note"`
		NoteableType string `json:"noteable_type"`
		NoteableID   int    `json:"noteable_id"`
	} `json:"object_attributes"`
}

// HandleNoteEvent processes when a developer replies to bot comment
func (h *Handler) HandleNoteEvent(ctx context.Context, event NoteEvent) error {
	// Skip if not a merge request comment
	if event.ObjectAttributes.NoteableType != "MergeRequest" {
		return nil
	}

	// Skip if this is the bot's own comment
	if event.User.Username == h.botUsername {
		return nil
	}

	noteBody := event.ObjectAttributes.Note

	// Check if this is a reply to the bot (simple heuristic)
	if !h.isReplyToBot(noteBody) {
		return nil
	}

	log.Printf("Processing chat response from user %s on MR !%d",
		event.User.Username, event.MergeRequest.IID)

	// Extract the developer's question
	question := h.extractQuestion(noteBody)

	// Get thread context (previous bot comments on this MR)
	threadContext, err := h.getThreadContext(ctx, event.Project.ID, event.MergeRequest.IID)
	if err != nil {
		log.Printf("Warning: Could not fetch thread context: %v", err)
		threadContext = "No previous context available"
	}

	// Generate AI response
	response, err := h.generateChatResponse(ctx, question, threadContext)
	if err != nil {
		return fmt.Errorf("failed to generate chat response: %w", err)
	}

	// Post the response back to GitLab
	err = h.gitlabClient.CreateMergeRequestNote(
		event.Project.ID,
		event.MergeRequest.IID,
		response,
	)
	if err != nil {
		return fmt.Errorf("failed to post chat response: %w", err)
	}

	log.Printf("Posted chat response to MR !%d", event.MergeRequest.IID)
	return nil
}

// isReplyToBot checks if the comment is likely a reply to the bot
func (h *Handler) isReplyToBot(noteBody string) bool {
	// Simple heuristics: check if comment mentions bot or contains question marks
	lowered := strings.ToLower(noteBody)

	// Check for bot mention
	if strings.Contains(lowered, "@"+strings.ToLower(h.botUsername)) {
		return true
	}

	// Check for question indicators
	questionIndicators := []string{
		"?", "why", "how", "what", "can you", "could you",
		"explain", "clarify", "help", "thanks", "thank you",
	}

	for _, indicator := range questionIndicators {
		if strings.Contains(lowered, indicator) {
			return true
		}
	}

	return false
}

// extractQuestion extracts the main question from the note
func (h *Handler) extractQuestion(noteBody string) string {
	// Remove bot mentions
	cleaned := strings.ReplaceAll(noteBody, "@"+h.botUsername, "")
	cleaned = strings.TrimSpace(cleaned)

	return cleaned
}

// getThreadContext fetches previous bot comments to provide context
func (h *Handler) getThreadContext(ctx context.Context, projectID, mrIID int) (string, error) {
	// In a real implementation, fetch all notes from the MR
	// and extract bot's previous comments
	// For now, return a simple placeholder

	// TODO: Implement actual thread context fetching
	// notes := h.gitlabClient.GetMergeRequestNotes(projectID, mrIID)
	// Build context from previous bot comments

	return "This is an ongoing code review conversation.", nil
}

// generateChatResponse uses LLM to generate a conversational response
func (h *Handler) generateChatResponse(ctx context.Context, question, threadContext string) (string, error) {
	// Build chat prompt
	chatCtx := prompts.ChatContext{
		FilePath:         "general",
		Line:             0,
		PreviousComment:  threadContext,
		DeveloperMessage: question,
		ThreadHistory:    threadContext,
	}

	chatPrompt := prompts.BuildChatPrompt(chatCtx)

	// Use LLM to generate response
	analysisResp, err := h.llmClient.AnalyzeCode(ctx, chatPrompt, "general")
	if err != nil {
		return "", fmt.Errorf("LLM call failed: %w", err)
	}

	// Extract the response text
	if len(analysisResp.Suggestions) > 0 {
		return analysisResp.Suggestions[0], nil
	}

	return "I understand your question. Could you please provide more specific details about what you'd like to know?", nil
}
