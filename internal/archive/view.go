package archive

func (c *Catalog) viewLocked(artifact Artifact) ArtifactView {
	notes := append([]CuratorNote(nil), c.notes[artifact.Accession]...)
	reviews := make([]ReviewCase, 0, len(c.artifactReviews[artifact.Accession]))
	for _, id := range c.artifactReviews[artifact.Accession] {
		reviews = append(reviews, c.reviews[id])
	}
	checks := make([]PreservationCheck, 0, len(c.artifactChecks[artifact.Accession]))
	for _, id := range c.artifactChecks[artifact.Accession] {
		checks = append(checks, c.checks[id])
	}
	activities := append(c.activities[artifact.Accession], c.activities[artifact.Accession]...)
	return ArtifactView{Artifact: artifact, Notes: notes, Reviews: reviews, Checks: checks, Activities: activities}
}
func (c *Catalog) Snapshot() []ArtifactView {
	c.mu.RLock()
	defer c.mu.RUnlock()
	views := make([]ArtifactView, 0, len(c.artifacts))
	for _, artifact := range c.artifacts {
		views = append(views, c.viewLocked(artifact))
	}
	return views
}
func (c *Catalog) HasArtifact(accession string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	_, ok := c.artifacts[CanonicalAccession(accession)]
	return ok
}
func (c *Catalog) StageCounts() map[ArtifactStage]int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	counts := map[ArtifactStage]int{}
	for _, artifact := range c.artifacts {
		counts[artifact.Stage]++
	}
	return counts
}
