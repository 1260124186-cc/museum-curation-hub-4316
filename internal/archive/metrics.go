package archive

type Metrics struct {
	TotalArtifacts    int `json:"total_artifacts"`
	DraftArtifacts    int `json:"draft_artifacts"`
	PendingReviews    int `json:"pending_reviews"`
	ReviewedArtifacts int `json:"reviewed_artifacts"`
	ScheduledChecks   int `json:"scheduled_checks"`
	AttentionNeeded   int `json:"attention_needed"`
}

func (c *Catalog) Metrics() Metrics {
	c.mu.RLock()
	defer c.mu.RUnlock()
	metric := Metrics{TotalArtifacts: len(c.artifacts)}
	for _, artifact := range c.artifacts {
		switch artifact.Stage {
		case StageDraft:
			metric.DraftArtifacts++
		case StageReviewPending:
			metric.PendingReviews++
		case StageReviewed:
			metric.ReviewedArtifacts++
		}
		if artifact.NeedsAttention {
			metric.AttentionNeeded++
		}
	}
	for _, check := range c.checks {
		if check.Status == CheckScheduled {
			metric.ScheduledChecks++
		}
	}
	return metric
}
func (m Metrics) Healthy() bool {
	return m.PendingReviews >= 0 && m.ScheduledChecks >= 0 && m.TotalArtifacts >= m.ReviewedArtifacts
}
func (m Metrics) ActiveWork() int { return m.PendingReviews + m.ScheduledChecks }
func (m Metrics) CompletionRate() float64 {
	if m.TotalArtifacts == 0 {
		return 0
	}
	return float64(m.ReviewedArtifacts) / float64(m.TotalArtifacts)
}
