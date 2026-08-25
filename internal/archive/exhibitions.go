package archive

import (
	"sort"
	"time"
)

type ExhibitionPlacement struct {
	ArtifactID string    `json:"artifact_id"`
	Gallery    string    `json:"gallery"`
	OpensAt    time.Time `json:"opens_at"`
	ClosesAt   time.Time `json:"closes_at"`
	Caption    string    `json:"caption"`
}
type ExhibitionPlan struct {
	Name       string                `json:"name"`
	Placements []ExhibitionPlacement `json:"placements"`
}

func NewExhibitionPlan(name string) ExhibitionPlan {
	return ExhibitionPlan{Name: Compact(name), Placements: []ExhibitionPlacement{}}
}
func (p *ExhibitionPlan) Place(artifactID, gallery string, opensAt, closesAt time.Time, caption string) error {
	placement := ExhibitionPlacement{ArtifactID: CanonicalAccession(artifactID), Gallery: Compact(gallery), OpensAt: opensAt.UTC(), ClosesAt: closesAt.UTC(), Caption: CleanNarrative(caption)}
	if placement.ArtifactID == "" {
		return Invalid("exhibition artifact", "must identify an artifact")
	}
	if placement.Gallery == "" {
		return Invalid("gallery", "must name a display space")
	}
	if !placement.ClosesAt.After(placement.OpensAt) {
		return Invalid("exhibition period", "must close after it opens")
	}
	if len(placement.Caption) < 6 {
		return Invalid("caption", "must describe the displayed artifact")
	}
	for _, existing := range p.Placements {
		if existing.ArtifactID == placement.ArtifactID && existing.OpensAt.Before(placement.ClosesAt) && placement.OpensAt.Before(existing.ClosesAt) {
			return Conflict("artifact has overlapping exhibition placements")
		}
	}
	p.Placements = append(p.Placements, placement)
	return nil
}
func (p ExhibitionPlan) ActiveAt(moment time.Time) []ExhibitionPlacement {
	active := []ExhibitionPlacement{}
	for _, placement := range p.Placements {
		if !moment.Before(placement.OpensAt) && moment.Before(placement.ClosesAt) {
			active = append(active, placement)
		}
	}
	sort.Slice(active, func(i, j int) bool { return active[i].Gallery < active[j].Gallery })
	return active
}
func (p ExhibitionPlan) Galleries() []string {
	set := map[string]struct{}{}
	for _, placement := range p.Placements {
		set[placement.Gallery] = struct{}{}
	}
	names := make([]string, 0, len(set))
	for name := range set {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
func (p ExhibitionPlan) DurationDays() int {
	earliest := time.Time{}
	latest := time.Time{}
	for _, placement := range p.Placements {
		if earliest.IsZero() || placement.OpensAt.Before(earliest) {
			earliest = placement.OpensAt
		}
		if latest.IsZero() || placement.ClosesAt.After(latest) {
			latest = placement.ClosesAt
		}
	}
	if earliest.IsZero() {
		return 0
	}
	return int(latest.Sub(earliest).Hours() / 24)
}
func (p ExhibitionPlan) Contains(artifactID string) bool {
	for _, placement := range p.Placements {
		if placement.ArtifactID == CanonicalAccession(artifactID) {
			return true
		}
	}
	return false
}
func (p ExhibitionPlan) CaptionFor(artifactID string) string {
	for _, placement := range p.Placements {
		if placement.ArtifactID == CanonicalAccession(artifactID) {
			return placement.Caption
		}
	}
	return ""
}
