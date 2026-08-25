package archive

func (c *Catalog) ScheduleCheck(accession, requestedBy string) (PreservationCheck, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	key := CanonicalAccession(accession)
	artifact, ok := c.artifacts[key]
	if !ok {
		return PreservationCheck{}, Missing("artifact", key)
	}
	if err := RequireStage(artifact.Stage, StageReviewed); err != nil {
		return PreservationCheck{}, err
	}
	if len(Compact(requestedBy)) < 2 {
		return PreservationCheck{}, Invalid("preservation specialist", "must identify the requester")
	}
	for _, id := range c.artifactChecks[key] {
		if c.checks[id].Status == CheckScheduled {
			return PreservationCheck{}, Conflict("an inspection is already scheduled")
		}
	}
	now := NormalizedNow(c.clock)
	check := PreservationCheck{ID: c.ids.Next("check"), ArtifactID: key, RequestedBy: Compact(requestedBy), Status: CheckScheduled, ScheduledAt: now}
	c.checks[check.ID] = check
	c.artifactChecks[key] = append(c.artifactChecks[key], check.ID)
	c.recordLocked(key, "preservation_scheduled", check.RequestedBy, "inspection scheduled")
	return check, nil
}
func (c *Catalog) CompleteCheck(id, actor, observation string, passed bool) (PreservationCheck, error) {
	if err := ValidateCheck(actor, observation); err != nil {
		return PreservationCheck{}, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	check, ok := c.checks[id]
	if !ok {
		return PreservationCheck{}, Missing("preservation check", id)
	}
	if check.Status != CheckScheduled {
		return PreservationCheck{}, Conflict("inspection was already completed")
	}
	artifact, ok := c.artifacts[check.ArtifactID]
	if !ok {
		return PreservationCheck{}, Missing("artifact", check.ArtifactID)
	}
	now := NormalizedNow(c.clock)
	check.CompletedAt = &now
	check.Observation = CleanNarrative(observation)
	if passed {
		check.Status = CheckPassed
		artifact.NeedsAttention = false
		c.recordLocked(artifact.Accession, "preservation_passed", Compact(actor), ShortText(check.Observation, 72))
	} else {
		check.Status = CheckFlagged
		artifact.NeedsAttention = true
		c.recordLocked(artifact.Accession, "preservation_flagged", Compact(actor), ShortText(check.Observation, 72))
	}
	artifact.LastCheckAt = &now
	artifact.UpdatedAt = now
	c.artifacts[artifact.Accession] = artifact
	c.checks[id] = check
	return check, nil
}
func (c *Catalog) ChecksFor(accession string) ([]PreservationCheck, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	key := CanonicalAccession(accession)
	if _, ok := c.artifacts[key]; !ok {
		return nil, Missing("artifact", key)
	}
	checkIDs := c.artifactChecks[key]
	result := []PreservationCheck{}
	for _, checkID := range checkIDs {
		check, present := c.checks[checkID]
		if present {
			result = append(result, check)
		}
	}
	c.recordLocked(key, "checks_viewed", "viewer", "opened preservation checks")
	return result, nil
}
func (c *Catalog) OpenCheckCount() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	total := 0
	for _, check := range c.checks {
		if check.Status == CheckScheduled {
			total++
		}
	}
	return total
}
