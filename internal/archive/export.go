package archive

import (
	"encoding/json"
	"sort"
)

type ExportBundle struct {
	Artifacts []ArtifactView `json:"artifacts"`
	Metrics   Metrics        `json:"metrics"`
}

func (c *Catalog) ExportJSON() ([]byte, error) {
	views := c.Snapshot()
	sort.Slice(views, func(i, j int) bool { return views[i].Artifact.Accession < views[j].Artifact.Accession })
	return json.MarshalIndent(ExportBundle{Artifacts: views, Metrics: c.Metrics()}, "", "  ")
}
func (c *Catalog) ExportForStage(stage ArtifactStage) ([]ArtifactView, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	result := []ArtifactView{}
	for _, artifact := range c.artifacts {
		if artifact.Stage == stage {
			result = append(result, c.viewLocked(artifact))
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Artifact.Accession < result[j].Artifact.Accession })
	return result, nil
}
func DecodeExport(data []byte) (ExportBundle, error) {
	var bundle ExportBundle
	err := json.Unmarshal(data, &bundle)
	return bundle, err
}
func BundleNames(bundle ExportBundle) []string {
	names := make([]string, 0, len(bundle.Artifacts))
	for _, view := range bundle.Artifacts {
		names = append(names, view.Artifact.Title)
	}
	sort.Strings(names)
	return names
}
