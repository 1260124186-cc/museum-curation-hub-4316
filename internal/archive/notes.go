package archive

import "sort"

func (c *Catalog) AddNote(accession, author, body string) (CuratorNote, error) {
	if err := ValidateNote(author, body); err != nil {
		return CuratorNote{}, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	key := CanonicalAccession(accession)
	artifact, ok := c.artifacts[key]
	if !ok {
		return CuratorNote{}, Missing("artifact", key)
	}
	if artifact.Stage == StageReviewPending {
		return CuratorNote{}, Forbidden("notes cannot change while a review is pending")
	}
	note := CuratorNote{ID: c.ids.Next("note"), ArtifactID: key, Author: Compact(author), Body: CleanNarrative(body), CreatedAt: NormalizedNow(c.clock)}
	c.notes[key] = append(c.notes[key], note)
	artifact.UpdatedAt = note.CreatedAt
	c.artifacts[key] = artifact
	c.recordLocked(key, "note_added", note.Author, ShortText(note.Body, 72))
	return note, nil
}
func (c *Catalog) NotesFor(accession string) ([]CuratorNote, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	key := CanonicalAccession(accession)
	if _, ok := c.artifacts[key]; !ok {
		return nil, Missing("artifact", key)
	}
	source := c.notes[key]
	notes := make([]CuratorNote, len(source))
	copy(notes, source)
	sort.SliceStable(notes, func(i, j int) bool {
		if notes[i].CreatedAt.Equal(notes[j].CreatedAt) {
			return notes[i].ID < notes[j].ID
		}
		return notes[i].CreatedAt.Before(notes[j].CreatedAt)
	})
	c.recordLocked(key, "notes_viewed", "viewer", "opened curator notes")
	return notes, nil
}
func (c *Catalog) HasSubstantiveNote(accession string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	for _, note := range c.notes[CanonicalAccession(accession)] {
		if len(CleanNarrative(note.Body)) >= 12 {
			return true
		}
	}
	return false
}
func (c *Catalog) NoteCount(accession string) int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.notes[CanonicalAccession(accession)])
}
