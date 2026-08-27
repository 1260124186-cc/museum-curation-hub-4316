package archive

import "sort"

func (c *Catalog) Search(query string) []Artifact {
	needle := KeyForTitle(query)
	c.mu.RLock()
	defer c.mu.RUnlock()
	result := []Artifact{}
	for _, artifact := range c.artifacts {
		if needle == "" || KeyForTitle(artifact.Title) == needle || containsFold(artifact.Title, needle) || containsFold(artifact.Medium, needle) {
			result = append(result, artifact)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Title < result[j].Title })
	return result
}
func containsFold(value, needle string) bool {
	value = KeyForTitle(value)
	for index := 0; index+len(needle) <= len(value); index++ {
		if value[index:index+len(needle)] == needle {
			return true
		}
	}
	return false
}
func (c *Catalog) FindByMedium(medium string) []Artifact { return c.Search(medium) }
func (c *Catalog) ReviewedSince(year string) []Artifact {
	c.mu.RLock()
	defer c.mu.RUnlock()
	items := []Artifact{}
	for _, artifact := range c.artifacts {
		if artifact.Stage == StageReviewed && artifact.Era >= Compact(year) {
			items = append(items, artifact)
		}
	}
	return items
}
