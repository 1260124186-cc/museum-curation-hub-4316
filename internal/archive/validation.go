package archive

import (
	"fmt"
	"strings"
)

func ValidateArtifact(accession, title, era, medium string) error {
	if len(CanonicalAccession(accession)) < 3 {
		return Invalid("accession", "must contain at least three characters")
	}
	if len(Compact(title)) < 3 {
		return Invalid("title", "must contain a descriptive title")
	}
	if len(Compact(era)) < 2 {
		return Invalid("era", "must identify a period")
	}
	if len(Compact(medium)) < 3 {
		return Invalid("medium", "must identify a material")
	}
	return nil
}
func ValidateNote(author, body string) error {
	if len(Compact(author)) < 2 {
		return Invalid("note author", "must identify the curator")
	}
	if len(CleanNarrative(body)) < 12 {
		return Invalid("note body", "must explain the curation context")
	}
	return nil
}
func ValidateDecision(decision, actor, reason string) (ReviewDecision, error) {
	normalized := ReviewDecision(strings.ToLower(Compact(decision)))
	if normalized != DecisionApprove && normalized != DecisionRevise {
		return "", Invalid("review decision", "use approve or revise")
	}
	if len(Compact(actor)) < 2 {
		return "", Invalid("reviewer", "must identify the reviewer")
	}
	if normalized == DecisionRevise && len(CleanNarrative(reason)) < 8 {
		return "", Invalid("revision reason", "must explain what needs attention")
	}
	return normalized, nil
}
func ValidateCheck(actor, observation string) error {
	if len(Compact(actor)) < 2 {
		return Invalid("preservation specialist", "must identify the actor")
	}
	if len(CleanNarrative(observation)) < 5 {
		return Invalid("observation", "must capture the inspection result")
	}
	return nil
}
func RequireStage(actual ArtifactStage, expected ArtifactStage) error {
	if actual != expected {
		return Forbidden(fmt.Sprintf("requires %s but artifact is %s", expected, actual))
	}
	return nil
}
