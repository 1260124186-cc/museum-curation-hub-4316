package archive

import (
	"testing"
	"time"
)

func testCatalog() *Catalog {
	return NewCatalog(FixedClock{Value: time.Date(2026, 8, 25, 9, 0, 0, 0, time.UTC)})
}
func TestRegisterAddNoteAndReview(t *testing.T) {
	catalog := testCatalog()
	artifact, err := catalog.Register("ARC-1", "Bronze Mirror", "1923", "bronze")
	if err != nil {
		t.Fatal(err)
	}
	if artifact.Stage != StageDraft {
		t.Fatalf("stage=%s", artifact.Stage)
	}
	if _, err := catalog.AddNote("ARC-1", "Lin", "Surface description and provenance were checked."); err != nil {
		t.Fatal(err)
	}
	review, err := catalog.SubmitReview("ARC-1", "Lin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := catalog.DecideReview(review.ID, "approve", "Mina", "looks complete"); err != nil {
		t.Fatal(err)
	}
	view, err := catalog.Get("ARC-1")
	if err != nil {
		t.Fatal(err)
	}
	if view.Artifact.Stage != StageReviewed {
		t.Fatalf("stage=%s", view.Artifact.Stage)
	}
}
func TestCannotReviewWithoutNote(t *testing.T) {
	catalog := testCatalog()
	_, _ = catalog.Register("ARC-2", "Paper Fan", "1912", "paper")
	if _, err := catalog.SubmitReview("ARC-2", "Li"); err == nil {
		t.Fatal("expected rule error")
	}
}
func TestCompletePreservationCheck(t *testing.T) {
	catalog := testCatalog()
	_, _ = catalog.Register("ARC-3", "Ink Stone", "1908", "stone")
	_, _ = catalog.AddNote("ARC-3", "Yu", "Material condition has been documented for review.")
	review, _ := catalog.SubmitReview("ARC-3", "Yu")
	_, _ = catalog.DecideReview(review.ID, "approve", "Qin", "approved")
	check, err := catalog.ScheduleCheck("ARC-3", "Bo")
	if err != nil {
		t.Fatal(err)
	}
	completed, err := catalog.CompleteCheck(check.ID, "Bo", "checksum and rendering preview are healthy", true)
	if err != nil {
		t.Fatal(err)
	}
	if completed.Status != CheckPassed {
		t.Fatalf("status=%s", completed.Status)
	}
}
