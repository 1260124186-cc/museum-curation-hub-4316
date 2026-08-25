package api

import (
    "example.com/museum-curation-hub/internal/archive"
    "net/http"
    "net/http/httptest"
    "testing"
)

func newReadOnlyActivityCatalog(t *testing.T) (*archive.Catalog, string) {
    t.Helper()
    catalog := archive.NewCatalog(archive.RealClock{})
    artifact, err := catalog.Register("READ-22", "Bronze Mirror", "1912", "bronze")
    if err != nil {
        t.Fatalf("register artifact: %v", err)
    }
    return catalog, artifact.Accession
}

func activityCount(t *testing.T, catalog *archive.Catalog, accession string) int {
    t.Helper()
    entries, err := catalog.ActivitiesFor(accession)
    if err != nil {
        t.Fatalf("activities: %v", err)
    }
    return len(entries)
}

func TestReadOnlyDetailDoesNotAddActivity(t *testing.T) {
    catalog, accession := newReadOnlyActivityCatalog(t)
    server := NewServer(catalog)
    before := activityCount(t, catalog, accession)

    request := httptest.NewRequest(http.MethodGet, "/api/artifacts/"+accession, nil)
    response := httptest.NewRecorder()
    server.ServeHTTP(response, request)
    if response.Code != http.StatusOK {
        t.Fatalf("detail status=%d body=%s", response.Code, response.Body.String())
    }
    if got := activityCount(t, catalog, accession); got != before {
        t.Fatalf("detail read changed activity count=%d want=%d", got, before)
    }
}

func TestReadPanelsLeaveActivityUnchanged(t *testing.T) {
    catalog, accession := newReadOnlyActivityCatalog(t)
    before := activityCount(t, catalog, accession)
    readers := []struct {
        name string
        read func() error
    }{
        {"notes", func() error { _, err := catalog.NotesFor(accession); return err }},
        {"reviews", func() error { _, err := catalog.ReviewsFor(accession); return err }},
        {"checks", func() error { _, err := catalog.ChecksFor(accession); return err }},
    }
    for _, reader := range readers {
        if err := reader.read(); err != nil {
            t.Fatalf("read %s: %v", reader.name, err)
        }
        if got := activityCount(t, catalog, accession); got != before {
            t.Fatalf("%s read changed activity count=%d want=%d", reader.name, got, before)
        }
    }
}

func TestReadOnlyViewsDoNotPolluteActivities(t *testing.T) {
    TestReadOnlyDetailDoesNotAddActivity(t)
    TestReadPanelsLeaveActivityUnchanged(t)
}
