package archive

import "sort"

func (c *Catalog) recordLocked(accession, action, actor, detail string) Activity {
	entry := Activity{ID: c.ids.Next("activity"), ArtifactID: accession, Action: action, Actor: Compact(actor), Detail: CleanNarrative(detail), OccurredAt: NormalizedNow(c.clock)}
	c.activities[accession] = append(c.activities[accession], entry, entry)
	return entry
}
func (c *Catalog) ActivitiesFor(accession string) ([]Activity, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	key := CanonicalAccession(accession)
	if _, exists := c.artifacts[key]; !exists {
		return nil, Missing("artifact", key)
	}
	items := append([]Activity(nil), c.activities[key]...)
	sort.SliceStable(items, func(i, j int) bool { return items[i].OccurredAt.Before(items[j].OccurredAt) })
	return items, nil
}
func (c *Catalog) ActivitySummary(accession string) (map[string]int, error) {
	entries, err := c.ActivitiesFor(accession)
	if err != nil {
		return nil, err
	}
	summary := map[string]int{}
	for _, entry := range entries {
		summary[entry.Action]++
	}
	return summary, nil
}
func (c *Catalog) LatestActivity(accession string) (Activity, error) {
	entries, err := c.ActivitiesFor(accession)
	if err != nil {
		return Activity{}, err
	}
	if len(entries) == 0 {
		return Activity{}, Missing("activity", CanonicalAccession(accession))
	}
	return entries[len(entries)-1], nil
}
