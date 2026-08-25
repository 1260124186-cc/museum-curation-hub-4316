package archive

import (
	"fmt"
	"sort"
	"strings"
)

type MetadataField struct {
	Name       string `json:"name"`
	Value      string `json:"value"`
	Source     string `json:"source"`
	Confidence int    `json:"confidence"`
}

type MetadataProfile struct {
	ArtifactID string          `json:"artifact_id"`
	Fields     []MetadataField `json:"fields"`
}

func NewMetadataProfile(artifactID string) MetadataProfile {
	return MetadataProfile{ArtifactID: CanonicalAccession(artifactID), Fields: []MetadataField{}}
}

func (p *MetadataProfile) Put(name, value, source string, confidence int) error {
	field := MetadataField{Name: Compact(name), Value: CleanNarrative(value), Source: Compact(source), Confidence: confidence}
	if field.Name == "" {
		return Invalid("metadata name", "cannot be empty")
	}
	if field.Value == "" {
		return Invalid("metadata value", "cannot be empty")
	}
	if field.Source == "" {
		return Invalid("metadata source", "must identify where the value came from")
	}
	if field.Confidence < 0 || field.Confidence > 100 {
		return Invalid("metadata confidence", "must be between 0 and 100")
	}
	for index := range p.Fields {
		if strings.EqualFold(p.Fields[index].Name, field.Name) {
			p.Fields[index] = field
			return nil
		}
	}
	p.Fields = append(p.Fields, field)
	return nil
}

func (p MetadataProfile) Value(name string) (string, bool) {
	wanted := Compact(name)
	for _, field := range p.Fields {
		if strings.EqualFold(field.Name, wanted) {
			return field.Value, true
		}
	}
	return "", false
}

func (p MetadataProfile) Missing(required []string) []string {
	absent := []string{}
	for _, name := range required {
		if _, found := p.Value(name); !found {
			absent = append(absent, Compact(name))
		}
	}
	sort.Strings(absent)
	return absent
}

func (p MetadataProfile) AverageConfidence() float64 {
	if len(p.Fields) == 0 {
		return 0
	}
	total := 0
	for _, field := range p.Fields {
		total += field.Confidence
	}
	return float64(total) / float64(len(p.Fields))
}

func (p MetadataProfile) ValidateForReview() error {
	missing := p.Missing([]string{"creator", "subject", "description"})
	if len(missing) > 0 {
		return fmt.Errorf("metadata profile is missing %s", strings.Join(missing, ", "))
	}
	if p.AverageConfidence() < 40 {
		return Invalid("metadata profile", "confidence is too low for peer review")
	}
	return nil
}

func (p MetadataProfile) Clone() MetadataProfile {
	fields := append([]MetadataField(nil), p.Fields...)
	return MetadataProfile{ArtifactID: p.ArtifactID, Fields: fields}
}

func (p MetadataProfile) Names() []string {
	unique := map[string]struct{}{}
	for _, field := range p.Fields {
		unique[field.Name] = struct{}{}
	}
	names := make([]string, 0, len(unique))
	for name := range unique {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool { return strings.ToLower(names[i]) < strings.ToLower(names[j]) })
	return names
}
