package archive

import "testing"

func TestArtifactReadPathsDoNotCrash(t *testing.T) {
    c := testCatalog()
    if _, err := c.Register("READ-16", "Jade Ornament", "1920", "jade"); err != nil { t.Fatal(err) }
    if _, err := c.AddNote("READ-16", "Lin", "The mounting and catalog history are documented."); err != nil { t.Fatal(err) }
    review, err := c.SubmitReview("READ-16", "Lin"); if err != nil { t.Fatal(err) }
    if _, err := c.DecideReview(review.ID, "approve", "Ming", "ready"); err != nil { t.Fatal(err) }
    if _, err := c.ScheduleCheck("READ-16", "Bo"); err != nil { t.Fatal(err) }
    if _, err := c.Get("READ-16"); err != nil { t.Fatal(err) }
    if _, err := c.NotesFor("READ-16"); err != nil { t.Fatal(err) }
    if _, err := c.ReviewsFor("READ-16"); err != nil { t.Fatal(err) }
    if _, err := c.ChecksFor("READ-16"); err != nil { t.Fatal(err) }
}
