package gitlab

import (
	"github.com/xanzy/go-gitlab"
)

// Client wraps the GitLab API client
type Client struct {
	client *gitlab.Client
}

// NewClient creates a new GitLab client
func NewClient(baseURL, token string) (*Client, error) {
	client, err := gitlab.NewClient(token, gitlab.WithBaseURL(baseURL))
	if err != nil {
		return nil, err
	}

	return &Client{
		client: client,
	}, nil
}

// GetMergeRequest retrieves a merge request by project ID and MR ID
func (c *Client) GetMergeRequest(projectID interface{}, mrID int) (*gitlab.MergeRequest, error) {
	mr, _, err := c.client.MergeRequests.GetMergeRequest(projectID, mrID, nil)
	return mr, err
}

// GetMergeRequestChanges retrieves the changes (diff) for a merge request
func (c *Client) GetMergeRequestChanges(projectID interface{}, mrID int) (*MergeRequest, error) {
	mr, _, err := c.client.MergeRequests.GetMergeRequestChanges(projectID, mrID, nil)
	if err != nil {
		return nil, err
	}
	return &MergeRequest{MergeRequest: mr}, nil
}

// CreateMergeRequestNote creates a comment on a merge request
func (c *Client) CreateMergeRequestNote(projectID interface{}, mrID int, body string) error {
	opts := &gitlab.CreateMergeRequestNoteOptions{
		Body: &body,
	}
	_, _, err := c.client.Notes.CreateMergeRequestNote(projectID, mrID, opts)
	return err
}

// UpdateMergeRequestLabels updates labels on a merge request
func (c *Client) UpdateMergeRequestLabels(projectID interface{}, mrID int, labels []string) error {
	// LabelOptions is type LabelOptions []string
	labelOptions := gitlab.LabelOptions(labels)
	opts := &gitlab.UpdateMergeRequestOptions{
		Labels: &labelOptions,
	}
	_, _, err := c.client.MergeRequests.UpdateMergeRequest(projectID, mrID, opts)
	return err
}

// MergeRequest wraps GitLab MergeRequest (Changes field already included)
type MergeRequest struct {
	*gitlab.MergeRequest
}

// MergeRequestEvent represents a GitLab merge request webhook event
type MergeRequestEvent struct {
	ObjectKind string `json:"object_kind"`
	User       struct {
		Name     string `json:"name"`
		Username string `json:"username"`
	} `json:"user"`
	Project struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"project"`
	ObjectAttributes struct {
		ID          int    `json:"iid"`
		Title       string `json:"title"`
		Description string `json:"description"`
		State       string `json:"state"`
		Action      string `json:"action"`
	} `json:"object_attributes"`
}
