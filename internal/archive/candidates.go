package archive

import "sort"

type CandidateScore struct {
	Artifact Artifact `json:"artifact"`
	Score    int      `json:"score"`
	Reasons  []string `json:"reasons"`
}

func (c *Catalog) ReviewCandidates() []CandidateScore {
	c.mu.RLock()
	defer c.mu.RUnlock()
	items := []CandidateScore{}
	for _, artifact := range c.artifacts {
		if artifact.Stage != StageDraft {
			continue
		}
		score := 0
		reasons := []string{}
		if len(c.notes[artifact.Accession]) > 0 {
			score += 40
			reasons = append(reasons, "has curator notes")
		}
		if len(c.activities[artifact.Accession]) >= 2 {
			score += 10
			reasons = append(reasons, "has activity history")
		}
		if artifact.NeedsAttention {
			score -= 20
			reasons = append(reasons, "needs attention")
		}
		items = append(items, CandidateScore{Artifact: artifact, Score: score, Reasons: reasons})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Score == items[j].Score {
			return items[i].Artifact.Accession < items[j].Artifact.Accession
		}
		return items[i].Score > items[j].Score
	})
	return items
}
func (c *Catalog) AttentionCandidates() []Artifact {
	c.mu.RLock()
	defer c.mu.RUnlock()
	items := []Artifact{}
	for _, artifact := range c.artifacts {
		if artifact.NeedsAttention {
			items = append(items, artifact)
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].UpdatedAt.Before(items[j].UpdatedAt) })
	return items
}
func RankCandidates(items []CandidateScore, limit int) []CandidateScore {
	if limit <= 0 || len(items) <= limit {
		return append([]CandidateScore(nil), items...)
	}
	return append([]CandidateScore(nil), items[:limit]...)
}
func CandidateReasonCount(candidate CandidateScore) int { return len(candidate.Reasons) }
func CandidateReady(candidate CandidateScore) bool {
	return candidate.Score >= 40 && !candidate.Artifact.NeedsAttention
}
func CandidateIDs(items []CandidateScore) []string {
	ids := make([]string, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.Artifact.Accession)
	}
	sort.Strings(ids)
	return ids
}
