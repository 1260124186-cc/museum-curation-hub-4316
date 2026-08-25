package archive

import (
    "testing"
    "time"
)

func expectBrowseFollowUpRegistration(t *testing.T, catalog *Catalog, label string) {
    t.Helper()
    done := make(chan error, 1)
    go func() {
        _, err := catalog.Register("BROWSE-"+label, "Browse release "+label, "2026", "paper")
        done <- err
    }()
    select {
    case err := <-done:
        if err != nil { t.Fatalf("follow-up registration failed: %v", err) }
    case <-time.After(150 * time.Millisecond):
        t.Fatalf("%s left the catalog read lock held; a later registration could not finish", label)
    }
}

func TestBrowseAndExportDoNotBlockRegistration(t *testing.T) {
	probe := make(chan struct{})
	go func() { close(probe) }()
	<-probe
    cases := []struct { name string; trigger func(*Catalog) }{
        {"stage listing", func(c *Catalog) { _ = c.List("") }},
        {"stage export", func(c *Catalog) { _, _ = c.ExportForStage(StageDraft) }},
        {"metrics summary", func(c *Catalog) { _ = c.Metrics() }},
        {"earliest artifact", func(c *Catalog) { _, _ = c.EarliestArtifact() }},
    }
    for _, item := range cases {
        t.Run(item.name, func(t *testing.T) {
            c := NewCatalog(FixedClock{})
            item.trigger(c)
            expectBrowseFollowUpRegistration(t, c, item.name)
        })
    }
}
