package metrics

import (
	"sync"
	"time"
)

// Service manages metrics collection and aggregation
type Service struct {
	mu               sync.RWMutex
	totalMRsReviewed int
	totalIssuesFound int
	issuesByCategory map[string]int
	issuesBySeverity map[string]int
	reviewTimes      []float64
	startTime        time.Time
}

// NewService creates a new metrics service
func NewService() *Service {
	return &Service{
		issuesByCategory: make(map[string]int),
		issuesBySeverity: make(map[string]int),
		reviewTimes:      make([]float64, 0),
		startTime:        time.Now(),
	}
}

// ReviewCompleted records a completed review
func (s *Service) ReviewCompleted(duration time.Duration, issuesCount int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.totalMRsReviewed++
	s.totalIssuesFound += issuesCount
	s.reviewTimes = append(s.reviewTimes, duration.Seconds())
}

// IssueFound records a found issue
func (s *Service) IssueFound(category, severity string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.issuesByCategory[category]++
	s.issuesBySeverity[severity]++
}

// GetMetrics returns current metrics snapshot
func (s *Service) GetMetrics() Metrics {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return Metrics{
		TotalMRsReviewed:  s.totalMRsReviewed,
		TotalIssuesFound:  s.totalIssuesFound,
		IssuesByCategory:  s.copyMap(s.issuesByCategory),
		IssuesBySeverity:  s.copyMap(s.issuesBySeverity),
		AverageReviewTime: s.calculateAverage(s.reviewTimes),
		HoursSaved:        s.calculateHoursSaved(),
		MoneySaved:        s.calculateMoneySaved(),
		Uptime:            time.Since(s.startTime).Seconds(),
	}
}

// Metrics represents the current state of all metrics
type Metrics struct {
	TotalMRsReviewed  int            `json:"total_mrs_reviewed"`
	TotalIssuesFound  int            `json:"total_issues_found"`
	IssuesByCategory  map[string]int `json:"issues_by_category"`
	IssuesBySeverity  map[string]int `json:"issues_by_severity"`
	AverageReviewTime float64        `json:"average_review_time_seconds"`
	HoursSaved        float64        `json:"hours_saved"`
	MoneySaved        float64        `json:"money_saved_usd"`
	Uptime            float64        `json:"uptime_seconds"`
}

// calculateAverage calculates the average of a slice of floats
func (s *Service) calculateAverage(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}

	sum := 0.0
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}

// calculateHoursSaved estimates hours saved based on reviewed MRs
// Assumption: Each manual review takes ~20 minutes on average
func (s *Service) calculateHoursSaved() float64 {
	const minutesPerReview = 20.0
	return (float64(s.totalMRsReviewed) * minutesPerReview) / 60.0
}

// calculateMoneySaved estimates money saved based on hours saved
// Assumption: Senior developer hourly rate is $100 (configurable)
func (s *Service) calculateMoneySaved() float64 {
	const seniorHourlyRate = 100.0
	return s.calculateHoursSaved() * seniorHourlyRate
}

// copyMap creates a copy of a map (for thread safety)
func (s *Service) copyMap(original map[string]int) map[string]int {
	copy := make(map[string]int)
	for k, v := range original {
		copy[k] = v
	}
	return copy
}

// DetailedMetrics provides more granular metrics for dashboard
type DetailedMetrics struct {
	Metrics
	ReviewsOverTime []ReviewMetric `json:"reviews_over_time"`
	TopIssues       []IssueMetric  `json:"top_issues"`
}

// ReviewMetric represents a single review's metrics
type ReviewMetric struct {
	Timestamp   time.Time `json:"timestamp"`
	ProjectID   int       `json:"project_id"`
	MRIID       int       `json:"mr_iid"`
	Duration    float64   `json:"duration_seconds"`
	IssuesFound int       `json:"issues_found"`
	Verdict     string    `json:"verdict"`
}

// IssueMetric represents aggregated issue statistics
type IssueMetric struct {
	Category    string `json:"category"`
	Severity    string `json:"severity"`
	Count       int    `json:"count"`
	Description string `json:"description"`
}
