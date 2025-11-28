package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/fortebank/ai-code-review-assistant/internal/chat"
	"github.com/fortebank/ai-code-review-assistant/internal/gitlab"
	"github.com/fortebank/ai-code-review-assistant/internal/metrics"
	"github.com/fortebank/ai-code-review-assistant/internal/reviewer"
)

// Handler manages HTTP requests and coordinates services
type Handler struct {
	gitlabClient   *gitlab.Client
	reviewer       *reviewer.Reviewer
	chatHandler    *chat.Handler
	metricsService *metrics.Service
	webhookSecret  string
}

// NewHandler creates a new HTTP handler
func NewHandler(
	gitlabClient *gitlab.Client,
	rev *reviewer.Reviewer,
	chatHandler *chat.Handler,
	metricsService *metrics.Service,
	webhookSecret string,
) *Handler {
	return &Handler{
		gitlabClient:   gitlabClient,
		reviewer:       rev,
		chatHandler:    chatHandler,
		metricsService: metricsService,
		webhookSecret:  webhookSecret,
	}
}

// HealthCheckResponse represents health check response
type HealthCheckResponse struct {
	Status  string `json:"status"`
	Time    string `json:"time"`
	Version string `json:"version"`
}

// HealthCheck handles health check requests
func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	response := HealthCheckResponse{
		Status:  "healthy",
		Time:    time.Now().Format(time.RFC3339),
		Version: "1.0.0",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// GitLabWebhook handles GitLab webhook events
func (h *Handler) GitLabWebhook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Verify webhook secret
	if !h.verifyWebhookSignature(r) {
		http.Error(w, "Invalid signature", http.StatusUnauthorized)
		return
	}

	// Read event type
	eventType := r.Header.Get("X-Gitlab-Event")

	log.Printf("Received GitLab webhook: %s", eventType)

	// Read body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read body", http.StatusBadRequest)
		return
	}

	// Handle different event types
	switch eventType {
	case "Merge Request Hook":
		h.handleMergeRequestEvent(w, body)
	case "Note Hook":
		h.handleNoteEvent(w, body)
	default:
		log.Printf("Unhandled event type: %s", eventType)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Event ignored"))
	}
}

// handleMergeRequestEvent processes merge request webhook events
func (h *Handler) handleMergeRequestEvent(w http.ResponseWriter, body []byte) {
	var event gitlab.MergeRequestEvent
	if err := json.Unmarshal(body, &event); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Only process on "open" or "update" actions
	action := event.ObjectAttributes.Action
	if action != "open" && action != "update" {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Action ignored"))
		return
	}

	log.Printf("Processing MR !%d: %s", event.ObjectAttributes.ID, event.ObjectAttributes.Title)

	// Process review asynchronously
	go h.processReview(event)

	w.WriteHeader(http.StatusAccepted)
	w.Write([]byte("Review initiated"))
}

// handleNoteEvent processes note (comment) webhook events
func (h *Handler) handleNoteEvent(w http.ResponseWriter, body []byte) {
	var event chat.NoteEvent
	if err := json.Unmarshal(body, &event); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Process chat response asynchronously
	go func() {
		ctx := context.Background()
		if err := h.chatHandler.HandleNoteEvent(ctx, event); err != nil {
			log.Printf("Error handling note event: %v", err)
		}
	}()

	w.WriteHeader(http.StatusAccepted)
	w.Write([]byte("Note processed"))
}

// processReview performs the actual code review
func (h *Handler) processReview(event gitlab.MergeRequestEvent) {
	startTime := time.Now()
	ctx := context.Background()

	projectID := event.Project.ID
	mrID := event.ObjectAttributes.ID

	// Fetch MR changes
	mr, err := h.gitlabClient.GetMergeRequestChanges(projectID, mrID)
	if err != nil {
		log.Printf("Error fetching MR changes: %v", err)
		return
	}

	// Build review request
	reviewReq := reviewer.ReviewRequest{
		ProjectID:      projectID,
		MergeRequestID: mrID,
		Diff:           buildDiffString(mr),
		Description:    mr.Description,
		Title:          mr.Title,
	}

	// Perform review
	result, err := h.reviewer.Review(ctx, reviewReq)
	if err != nil {
		log.Printf("Error performing review: %v", err)
		return
	}

	// Post comments to GitLab
	for _, comment := range result.Comments {
		commentBody := fmt.Sprintf("**[%s]** %s\n\n%s",
			comment.Category,
			comment.Message,
			comment.FilePath)

		if err := h.gitlabClient.CreateMergeRequestNote(projectID, mrID, commentBody); err != nil {
			log.Printf("Error posting comment: %v", err)
		}
	}

	// Post summary
	summaryComment := fmt.Sprintf("## Code Review Summary\n\n%s\n\n**Recommendation:** %s\n**Confidence:** %.0f%%",
		result.Summary,
		result.Suggestion,
		result.Confidence*100)

	if err := h.gitlabClient.CreateMergeRequestNote(projectID, mrID, summaryComment); err != nil {
		log.Printf("Error posting summary: %v", err)
	}

	// Update labels
	if err := h.gitlabClient.UpdateMergeRequestLabels(projectID, mrID, result.Labels); err != nil {
		log.Printf("Error updating labels: %v", err)
	}

	// Record metrics
	duration := time.Since(startTime)
	h.metricsService.ReviewCompleted(duration, len(result.Comments))

	for _, comment := range result.Comments {
		h.metricsService.IssueFound(comment.Category, string(comment.Message))
	}

	log.Printf("Review completed for MR !%d in %v", mrID, duration)
}

// GetMetrics returns current metrics
func (h *Handler) GetMetrics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	metrics := h.metricsService.GetMetrics()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(metrics)
}

// verifyWebhookSignature verifies the GitLab webhook signature
func (h *Handler) verifyWebhookSignature(r *http.Request) bool {
	if h.webhookSecret == "" {
		return true // Skip verification if no secret configured
	}

	signature := r.Header.Get("X-Gitlab-Token")
	return signature == h.webhookSecret
}

// buildDiffString constructs a diff string from MR changes
func buildDiffString(mr *gitlab.MergeRequest) string {
	// TODO: Properly format the diff from mr.Changes
	// For now, return a placeholder
	diff := ""
	for _, change := range mr.Changes {
		diff += fmt.Sprintf("File: %s\nDiff: %s\n\n", change.NewPath, change.Diff)
	}
	if diff == "" {
		return "No changes"
	}
	return diff
}

// ReviewManual handles manual review requests via API
func (h *Handler) ReviewManual(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		ProjectID int `json:"project_id"`
		MRIID     int `json:"mr_iid"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Trigger review asynchronously
	go func() {
		event := gitlab.MergeRequestEvent{
			Project: struct {
				ID   int    `json:"id"`
				Name string `json:"name"`
			}{
				ID: req.ProjectID,
			},
			ObjectAttributes: struct {
				ID          int    `json:"iid"`
				Title       string `json:"title"`
				Description string `json:"description"`
				State       string `json:"state"`
				Action      string `json:"action"`
			}{
				ID:     req.MRIID,
				Action: "open",
			},
		}
		h.processReview(event)
	}()

	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(map[string]string{
		"status": "Review initiated",
	})
}
