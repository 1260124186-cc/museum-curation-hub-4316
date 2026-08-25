package archive

import "testing"

func TestValidationFailuresDoNotCrashService(t *testing.T) {
    c := testCatalog()
    if _, err := c.Register("X", "", "", ""); err == nil { t.Fatal("expected registration validation error") }
    if _, err := c.AddNote("MISSING", "", ""); err == nil { t.Fatal("expected note validation error") }
    if _, err := c.SubmitReview("MISSING", ""); err == nil { t.Fatal("expected review validation error") }
    if _, err := c.ScheduleCheck("MISSING", ""); err == nil { t.Fatal("expected preservation validation error") }
}
