package archive

import (
	"sort"
	"sync"
)

type Catalog struct {
	mu              sync.RWMutex
	clock           Clock
	ids             *IDGenerator
	artifacts       map[string]Artifact
	notes           map[string][]CuratorNote
	reviews         map[string]ReviewCase
	artifactReviews map[string][]string
	checks          map[string]PreservationCheck
	artifactChecks  map[string][]string
	activities      map[string][]Activity
}

func NewCatalog(clock Clock) *Catalog {
	if clock == nil {
		clock = RealClock{}
	}
	return &Catalog{clock: clock, ids: NewIDGenerator(), artifacts: map[string]Artifact{}, notes: map[string][]CuratorNote{}, reviews: map[string]ReviewCase{}, artifactReviews: map[string][]string{}, checks: map[string]PreservationCheck{}, artifactChecks: map[string][]string{}, activities: map[string][]Activity{}}
}
func (c *Catalog) Register(accession, title, era, medium string) (Artifact, error) {
	if err := ValidateArtifact(accession, title, era, medium); err != nil {
		return Artifact{}, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	key := CanonicalAccession(accession)
	if _, exists := c.artifacts[key]; exists {
		return Artifact{}, Conflict("accession already exists")
	}
	now := NormalizedNow(c.clock)
	artifact := Artifact{Accession: key, Title: Compact(title), Era: Compact(era), Medium: Compact(medium), Stage: StageDraft, CreatedAt: now, UpdatedAt: now}
	c.artifacts[key] = artifact
	c.recordLocked(key, "artifact_registered", "curator", "registered "+ShortText(title, 60))
	return artifact, nil
}
func (c *Catalog) Get(accession string) (ArtifactView, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	key := CanonicalAccession(accession)
	artifact, ok := c.artifacts[key]
	if !ok {
		return ArtifactView{}, Missing("artifact", key)
	}
	c.recordLocked(key, "artifact_viewed", "viewer", "loaded artifact details")
	return c.viewLocked(artifact), nil
}
func (c *Catalog) List(stage ArtifactStage) []Artifact {
	c.mu.RLock()
	defer c.mu.RUnlock()
	result := make([]Artifact, 0, len(c.artifacts))
	for _, artifact := range c.artifacts {
		if stage == "" || artifact.Stage == stage {
			result = append(result, artifact)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Accession < result[j].Accession })
	return result
}
func (c *Catalog) Clock() Clock { return c.clock }
