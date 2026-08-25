package archive

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

type DigitizationState string

const (
	DigitizationQueued    DigitizationState = "queued"
	DigitizationCapturing DigitizationState = "capturing"
	DigitizationReady     DigitizationState = "ready"
	DigitizationRejected  DigitizationState = "rejected"
)

type DigitizationAsset struct {
	ID          string            `json:"id"`
	ArtifactID  string            `json:"artifact_id"`
	State       DigitizationState `json:"state"`
	Operator    string            `json:"operator"`
	Format      string            `json:"format"`
	PixelWidth  int               `json:"pixel_width"`
	PixelHeight int               `json:"pixel_height"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	Issues      []string          `json:"issues"`
}

type DigitizationBatch struct {
	Name   string              `json:"name"`
	Assets []DigitizationAsset `json:"assets"`
}

func NewDigitizationBatch(name string) DigitizationBatch {
	return DigitizationBatch{Name: Compact(name), Assets: []DigitizationAsset{}}
}

func (b *DigitizationBatch) Queue(id, artifactID, operator string, at time.Time) (DigitizationAsset, error) {
	asset := DigitizationAsset{
		ID:         Compact(id),
		ArtifactID: CanonicalAccession(artifactID),
		State:      DigitizationQueued,
		Operator:   Compact(operator),
		CreatedAt:  at.UTC(),
		UpdatedAt:  at.UTC(),
	}
	if asset.ID == "" {
		return DigitizationAsset{}, Invalid("digitization id", "cannot be empty")
	}
	if asset.ArtifactID == "" {
		return DigitizationAsset{}, Invalid("digitization artifact", "cannot be empty")
	}
	if len(asset.Operator) < 2 {
		return DigitizationAsset{}, Invalid("digitization operator", "must identify a technician")
	}
	for _, existing := range b.Assets {
		if existing.ID == asset.ID {
			return DigitizationAsset{}, Conflict("digitization id already exists")
		}
	}
	b.Assets = append(b.Assets, asset)
	return asset, nil
}

func (b *DigitizationBatch) Start(id string, at time.Time) error {
	index := b.indexOf(id)
	if index < 0 {
		return Missing("digitization asset", Compact(id))
	}
	if b.Assets[index].State != DigitizationQueued {
		return Forbidden("only queued digitization assets can start")
	}
	b.Assets[index].State = DigitizationCapturing
	b.Assets[index].UpdatedAt = at.UTC()
	return nil
}

func (b *DigitizationBatch) Finish(id, format string, width, height int, at time.Time) error {
	index := b.indexOf(id)
	if index < 0 {
		return Missing("digitization asset", Compact(id))
	}
	asset := &b.Assets[index]
	if asset.State != DigitizationCapturing {
		return Forbidden("only active digitization assets can finish")
	}
	if len(Compact(format)) < 3 {
		return Invalid("digitization format", "must identify the produced media")
	}
	if width < 256 || height < 256 {
		return Invalid("digitization dimensions", "must be at least 256 pixels in each direction")
	}
	asset.State, asset.Format, asset.PixelWidth, asset.PixelHeight, asset.UpdatedAt = DigitizationReady, strings.ToLower(Compact(format)), width, height, at.UTC()
	return nil
}

func (b *DigitizationBatch) Reject(id, issue string, at time.Time) error {
	index := b.indexOf(id)
	if index < 0 {
		return Missing("digitization asset", Compact(id))
	}
	asset := &b.Assets[index]
	if asset.State == DigitizationReady {
		return Conflict("ready digitization assets cannot be rejected")
	}
	if len(CleanNarrative(issue)) < 6 {
		return Invalid("digitization issue", "must explain why capture was rejected")
	}
	asset.State = DigitizationRejected
	asset.Issues = append(asset.Issues, CleanNarrative(issue))
	asset.UpdatedAt = at.UTC()
	return nil
}

func (b DigitizationBatch) ReadyAssets() []DigitizationAsset {
	items := []DigitizationAsset{}
	for _, asset := range b.Assets {
		if asset.State == DigitizationReady {
			items = append(items, asset)
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].ArtifactID < items[j].ArtifactID })
	return items
}

func (b DigitizationBatch) CompletionSummary() string {
	ready, rejected := 0, 0
	for _, asset := range b.Assets {
		if asset.State == DigitizationReady {
			ready++
		}
		if asset.State == DigitizationRejected {
			rejected++
		}
	}
	return fmt.Sprintf("%d ready, %d rejected, %d total", ready, rejected, len(b.Assets))
}

func (b DigitizationBatch) indexOf(id string) int {
	for index, asset := range b.Assets {
		if asset.ID == Compact(id) {
			return index
		}
	}
	return -1
}
