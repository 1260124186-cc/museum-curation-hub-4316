package archive

import "time"

type ArtifactStage string

const (
	StageDraft         ArtifactStage = "draft"
	StageReviewPending ArtifactStage = "review_pending"
	StageReviewed      ArtifactStage = "reviewed"
)

type Artifact struct {
	Accession      string        `json:"accession"`
	Title          string        `json:"title"`
	Era            string        `json:"era"`
	Medium         string        `json:"medium"`
	Stage          ArtifactStage `json:"stage"`
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
	LastCheckAt    *time.Time    `json:"last_check_at,omitempty"`
	NeedsAttention bool          `json:"needs_attention"`
}
type CuratorNote struct {
	ID         string    `json:"id"`
	ArtifactID string    `json:"artifact_id"`
	Author     string    `json:"author"`
	Body       string    `json:"body"`
	CreatedAt  time.Time `json:"created_at"`
}
type ReviewDecision string

const (
	DecisionApprove ReviewDecision = "approve"
	DecisionRevise  ReviewDecision = "revise"
)

type ReviewCase struct {
	ID          string         `json:"id"`
	ArtifactID  string         `json:"artifact_id"`
	SubmittedBy string         `json:"submitted_by"`
	Status      string         `json:"status"`
	Decision    ReviewDecision `json:"decision,omitempty"`
	Reason      string         `json:"reason,omitempty"`
	DecidedBy   string         `json:"decided_by,omitempty"`
	SubmittedAt time.Time      `json:"submitted_at"`
	DecidedAt   *time.Time     `json:"decided_at,omitempty"`
}
type CheckStatus string

const (
	CheckScheduled CheckStatus = "scheduled"
	CheckPassed    CheckStatus = "passed"
	CheckFlagged   CheckStatus = "flagged"
)

type PreservationCheck struct {
	ID          string      `json:"id"`
	ArtifactID  string      `json:"artifact_id"`
	RequestedBy string      `json:"requested_by"`
	Status      CheckStatus `json:"status"`
	Observation string      `json:"observation,omitempty"`
	ScheduledAt time.Time   `json:"scheduled_at"`
	CompletedAt *time.Time  `json:"completed_at,omitempty"`
}
type Activity struct {
	ID         string    `json:"id"`
	ArtifactID string    `json:"artifact_id"`
	Action     string    `json:"action"`
	Actor      string    `json:"actor"`
	Detail     string    `json:"detail"`
	OccurredAt time.Time `json:"occurred_at"`
}
type ArtifactView struct {
	Artifact   Artifact            `json:"artifact"`
	Notes      []CuratorNote       `json:"notes"`
	Reviews    []ReviewCase        `json:"reviews"`
	Checks     []PreservationCheck `json:"checks"`
	Activities []Activity          `json:"activities"`
}
