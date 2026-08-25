package archive

import (
	"sort"
	"time"
)

type ProvenanceEntry struct {
	Holder   string `json:"holder"`
	Place    string `json:"place"`
	FromYear int    `json:"from_year"`
	ToYear   int    `json:"to_year"`
	Evidence string `json:"evidence"`
}

type ProvenanceChain struct {
	ArtifactID string            `json:"artifact_id"`
	Entries    []ProvenanceEntry `json:"entries"`
}

func NewProvenanceChain(artifactID string) ProvenanceChain {
	return ProvenanceChain{ArtifactID: CanonicalAccession(artifactID)}
}

func (p *ProvenanceChain) Add(holder, place string, fromYear, toYear int, evidence string) error {
	entry := ProvenanceEntry{Holder: Compact(holder), Place: Compact(place), FromYear: fromYear, ToYear: toYear, Evidence: CleanNarrative(evidence)}
	if entry.Holder == "" {
		return Invalid("provenance holder", "must name a person or institution")
	}
	if entry.Place == "" {
		return Invalid("provenance place", "must name a location")
	}
	if entry.FromYear < 1 || entry.ToYear < entry.FromYear {
		return Invalid("provenance period", "must be an increasing year range")
	}
	if entry.ToYear > time.Now().UTC().Year()+1 {
		return Invalid("provenance period", "cannot extend far beyond the present")
	}
	if len(entry.Evidence) < 8 {
		return Invalid("provenance evidence", "must cite the supporting observation")
	}
	p.Entries = append(p.Entries, entry)
	sort.SliceStable(p.Entries, func(i, j int) bool { return p.Entries[i].FromYear < p.Entries[j].FromYear })
	return nil
}

func (p ProvenanceChain) Covers(year int) bool {
	for _, entry := range p.Entries {
		if entry.FromYear <= year && year <= entry.ToYear {
			return true
		}
	}
	return false
}

func (p ProvenanceChain) Gaps() [][2]int {
	gaps := [][2]int{}
	if len(p.Entries) < 2 {
		return gaps
	}
	for index := 1; index < len(p.Entries); index++ {
		previous, current := p.Entries[index-1], p.Entries[index]
		if current.FromYear > previous.ToYear+1 {
			gaps = append(gaps, [2]int{previous.ToYear + 1, current.FromYear - 1})
		}
	}
	return gaps
}

func (p ProvenanceChain) Latest() (ProvenanceEntry, bool) {
	if len(p.Entries) == 0 {
		return ProvenanceEntry{}, false
	}
	return p.Entries[len(p.Entries)-1], true
}

func (p ProvenanceChain) IsContinuous() bool { return len(p.Gaps()) == 0 && len(p.Entries) > 0 }

func (p ProvenanceChain) Summary() string {
	latest, ok := p.Latest()
	if !ok {
		return "no documented provenance"
	}
	return latest.Holder + " in " + latest.Place
}
