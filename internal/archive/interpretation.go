package archive

import (
	"sort"
	"strings"
	"time"
)

type InterpretationKind string

const (
	InterpretationLabel    InterpretationKind = "label"
	InterpretationTimeline InterpretationKind = "timeline"
	InterpretationContext  InterpretationKind = "context"
)

type Interpretation struct {
	ID         string             `json:"id"`
	ArtifactID string             `json:"artifact_id"`
	Kind       InterpretationKind `json:"kind"`
	Heading    string             `json:"heading"`
	Text       string             `json:"text"`
	Author     string             `json:"author"`
	Tags       []string           `json:"tags"`
	RevisedAt  time.Time          `json:"revised_at"`
}

type InterpretationSet struct{ items map[string]Interpretation }

func NewInterpretationSet() InterpretationSet {
	return InterpretationSet{items: map[string]Interpretation{}}
}

func (s *InterpretationSet) Add(item Interpretation) error {
	item.ID, item.ArtifactID, item.Heading, item.Text, item.Author = Compact(item.ID), CanonicalAccession(item.ArtifactID), Compact(item.Heading), CleanNarrative(item.Text), Compact(item.Author)
	if item.ID == "" {
		return Invalid("interpretation id", "cannot be empty")
	}
	if item.ArtifactID == "" {
		return Invalid("interpretation artifact", "cannot be empty")
	}
	if item.Kind != InterpretationLabel && item.Kind != InterpretationTimeline && item.Kind != InterpretationContext {
		return Invalid("interpretation kind", "must be label, timeline, or context")
	}
	if len(item.Heading) < 4 {
		return Invalid("interpretation heading", "must introduce the public text")
	}
	if len(item.Text) < 24 {
		return Invalid("interpretation text", "must provide useful visitor context")
	}
	if len(item.Author) < 2 {
		return Invalid("interpretation author", "must identify the writer")
	}
	if _, exists := s.items[item.ID]; exists {
		return Conflict("interpretation id already exists")
	}
	item.Tags = NormalizeTags(item.Tags)
	s.items[item.ID] = item
	return nil
}

func (s *InterpretationSet) Revise(id, text string, at time.Time) error {
	item, exists := s.items[Compact(id)]
	if !exists {
		return Missing("interpretation", Compact(id))
	}
	updated := CleanNarrative(text)
	if len(updated) < 24 {
		return Invalid("interpretation text", "must retain meaningful context")
	}
	item.Text, item.RevisedAt = updated, at.UTC()
	s.items[item.ID] = item
	return nil
}

func (s InterpretationSet) ForArtifact(artifactID string) []Interpretation {
	key := CanonicalAccession(artifactID)
	items := []Interpretation{}
	for _, item := range s.items {
		if item.ArtifactID == key {
			items = append(items, item)
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Heading < items[j].Heading })
	return items
}

func (s InterpretationSet) FindByTag(tag string) []Interpretation {
	needle := strings.ToLower(Compact(tag))
	items := []Interpretation{}
	for _, item := range s.items {
		for _, itemTag := range item.Tags {
			if strings.EqualFold(itemTag, needle) {
				items = append(items, item)
				break
			}
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })
	return items
}

func NormalizeTags(tags []string) []string {
	seen := map[string]string{}
	for _, tag := range tags {
		value := Compact(tag)
		if value != "" {
			seen[strings.ToLower(value)] = value
		}
	}
	result := make([]string, 0, len(seen))
	for _, value := range seen {
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}

func (s InterpretationSet) Count() int { return len(s.items) }

func (s InterpretationSet) HasKind(artifactID string, kind InterpretationKind) bool {
	for _, item := range s.ForArtifact(artifactID) {
		if item.Kind == kind {
			return true
		}
	}
	return false
}
