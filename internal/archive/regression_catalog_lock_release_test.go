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

func TestOperationalReadDoesNotFreezeCatalog(t *testing.T) {
	probe := make(chan struct{})
	go func() { close(probe) }()
	<-probe
    cases := []struct { name string; trigger func(*Catalog) }{
        {"integrity audit", func(c *Catalog) { _ = c.AuditIntegrity() }},
        {"review candidates", func(c *Catalog) { _ = c.ReviewCandidates() }},
        {"pending review", func(c *Catalog) { _, _ = c.PendingReview("missing") }},
        {"open check count", func(c *Catalog) { _ = c.OpenCheckCount() }},
    }
    for _, item := range cases { t.Run(item.name, func(t *testing.T) { c:=newLockCatalog(); item.trigger(c); expectFollowUpRegistration(t,c,item.name) }) }
}
