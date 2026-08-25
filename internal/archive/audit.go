package archive

import "fmt"

type IntegrityIssue struct {
	ArtifactID string `json:"artifact_id"`
	Message    string `json:"message"`
}

func (c *Catalog) AuditIntegrity() []IntegrityIssue {
	c.mu.RLock()
	defer c.mu.RUnlock()
	issues := []IntegrityIssue{}
	for id, artifact := range c.artifacts {
		if id != artifact.Accession {
			issues = append(issues, IntegrityIssue{ArtifactID: id, Message: "map key differs from accession"})
		}
		if artifact.Stage == StageReviewPending && len(c.artifactReviews[id]) == 0 {
			issues = append(issues, IntegrityIssue{ArtifactID: id, Message: "pending artifact has no review case"})
		}
		if artifact.LastCheckAt != nil && len(c.artifactChecks[id]) == 0 {
			issues = append(issues, IntegrityIssue{ArtifactID: id, Message: "last check time exists without a check"})
		}
	}
	return issues
}
func (c *Catalog) RequireIntegrity() error {
	issues := c.AuditIntegrity()
	if len(issues) == 0 {
		return nil
	}
	return fmt.Errorf("catalog integrity failed: %s", issues[0].Message)
}
func (c *Catalog) CountActivities(accession string) (int, error) {
	events, err := c.ActivitiesFor(accession)
	if err != nil {
		return 0, err
	}
	return len(events), nil
}
func (c *Catalog) EarliestArtifact() (Artifact, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	var chosen Artifact
	found := false
	for _, artifact := range c.artifacts {
		if !found || artifact.CreatedAt.Before(chosen.CreatedAt) {
			chosen = artifact
			found = true
		}
	}
	return chosen, found
}
