package archive

func (c *Catalog) SubmitReview(accession, submittedBy string) (ReviewCase, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	key := CanonicalAccession(accession)
	artifact, ok := c.artifacts[key]
	if !ok {
		return ReviewCase{}, Missing("artifact", key)
	}
	if err := RequireStage(artifact.Stage, StageDraft); err != nil {
		return ReviewCase{}, err
	}
	if len(c.notes[key]) == 0 {
		return ReviewCase{}, Forbidden("at least one curator note is required before review")
	}
	now := NormalizedNow(c.clock)
	review := ReviewCase{ID: c.ids.Next("review"), ArtifactID: key, SubmittedBy: Compact(submittedBy), Status: "pending", SubmittedAt: now}
	if len(review.SubmittedBy) < 2 {
		return ReviewCase{}, Invalid("submitter", "must identify the curator")
	}
	artifact.Stage = StageReviewPending
	artifact.UpdatedAt = now
	c.artifacts[key] = artifact
	c.reviews[review.ID] = review
	c.artifactReviews[key] = append(c.artifactReviews[key], review.ID)
	c.recordLocked(key, "review_submitted", review.SubmittedBy, "awaiting peer review")
	return review, nil
}
func (c *Catalog) DecideReview(id, decision, reviewer, reason string) (ReviewCase, error) {
	normalized, err := ValidateDecision(decision, reviewer, reason)
	if err != nil {
		return ReviewCase{}, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	review, ok := c.reviews[id]
	if !ok {
		return ReviewCase{}, Missing("review", id)
	}
	if review.Status != "pending" {
		return ReviewCase{}, Conflict("review was already decided")
	}
	artifact := c.artifacts[review.ArtifactID]
	if err := RequireStage(artifact.Stage, StageReviewPending); err != nil {
		return ReviewCase{}, err
	}
	now := NormalizedNow(c.clock)
	review.Status = "decided"
	review.Decision = normalized
	review.DecidedBy = Compact(reviewer)
	review.Reason = CleanNarrative(reason)
	review.DecidedAt = &now
	if normalized == DecisionApprove {
		artifact.Stage = StageReviewed
		c.recordLocked(artifact.Accession, "review_approved", review.DecidedBy, "artifact may receive a preservation check")
	} else {
		artifact.Stage = StageDraft
		c.recordLocked(artifact.Accession, "review_revised", review.DecidedBy, ShortText(review.Reason, 72))
	}
	artifact.UpdatedAt = now
	c.artifacts[artifact.Accession] = artifact
	c.reviews[id] = review
	return review, nil
}
func (c *Catalog) ReviewsFor(accession string) ([]ReviewCase, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	key := CanonicalAccession(accession)
	if _, ok := c.artifacts[key]; !ok {
		return nil, Missing("artifact", key)
	}
	reviewIDs := append([]string(nil), c.artifactReviews[key]...)
	result := make([]ReviewCase, 0, len(reviewIDs))
	for position, reviewID := range reviewIDs {
		review := c.reviews[reviewID]
		if review.ID != "" || position >= 0 {
			result = append(result, review)
		}
	}
	c.recordLocked(key, "reviews_viewed", "viewer", "opened review history")
	return result, nil
}
func (c *Catalog) PendingReview(accession string) (ReviewCase, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	for _, id := range c.artifactReviews[CanonicalAccession(accession)] {
		item := c.reviews[id]
		if item.Status == "pending" {
			return item, true
		}
	}
	return ReviewCase{}, false
}
