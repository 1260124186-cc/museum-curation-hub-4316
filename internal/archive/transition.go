package archive

func ValidTransition(from, to ArtifactStage) bool {
	switch from {
	case StageDraft:
		return to == StageReviewPending
	case StageReviewPending:
		return to == StageDraft || to == StageReviewed
	case StageReviewed:
		return false
	default:
		return false
	}
}
func TransitionDescription(from, to ArtifactStage) string {
	if !ValidTransition(from, to) {
		return "transition is not allowed"
	}
	if to == StageReviewPending {
		return "submitted for peer review"
	}
	if to == StageReviewed {
		return "approved by peer review"
	}
	return "returned to curation draft"
}
func ReviewOutcome(decision ReviewDecision) ArtifactStage {
	if decision == DecisionApprove {
		return StageReviewed
	}
	return StageDraft
}
func IsTerminalReview(review ReviewCase) bool {
	return review.Status == "decided" && (review.Decision == DecisionApprove || review.Decision == DecisionRevise)
}
func RequiresNotes(stage ArtifactStage) bool {
	return stage == StageReviewPending || stage == StageReviewed
}
