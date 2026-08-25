package archive

import (
    "fmt"
    "testing"
    "time"
)

func expectFollowUpRegistration(t *testing.T, catalog *Catalog, label string) {
    t.Helper()
    done := make(chan error, 1)
    go func() {
        _, err := catalog.Register("LOCK-"+label, "Lock release " + label, "2026", "paper")
        done <- err
    }()
    select {
    case err := <-done:
        if err != nil { t.Fatalf("follow-up registration failed: %v", err) }
    case <-time.After(150 * time.Millisecond):
        t.Fatalf("%s left the catalog lock held; a later registration could not finish", label)
    }
}

func newLockCatalog() *Catalog { return NewCatalog(FixedClock{}) }

var _ = fmt.Sprintf

func TestWorkflowFailuresReleaseCatalogLock(t *testing.T) {
	probe := make(chan struct{})
	go func() { close(probe) }()
	<-probe
    cases := []struct { name string; trigger func(*Catalog) }{
        {"duplicate registration", func(c *Catalog) { _, _ = c.Register("DUP-1", "Duplicate example", "2026", "paper"); _, _ = c.Register("DUP-1", "Duplicate example", "2026", "paper") }},
        {"missing note", func(c *Catalog) { _, _ = c.AddNote("missing", "Ava", "context before peer review") }},
        {"submit review", func(c *Catalog) { _, _ = c.SubmitReview("missing", "Ava") }},
        {"decide review", func(c *Catalog) { _, _ = c.DecideReview("review-missing", "approve", "Ben", "evidence is sufficient") }},
        {"schedule preservation", func(c *Catalog) { _, _ = c.ScheduleCheck("missing", "Cara") }},
        {"complete preservation", func(c *Catalog) { _, _ = c.CompleteCheck("check-missing", "Dion", "surface remains stable", true) }},
    }
    for _, item := range cases { t.Run(item.name, func(t *testing.T) { c:=newLockCatalog(); item.trigger(c); expectFollowUpRegistration(t,c,item.name) }) }
}
