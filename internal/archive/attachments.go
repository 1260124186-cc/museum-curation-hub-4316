package archive

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"sort"
	"strings"
)

type Attachment struct {
	Name      string `json:"name"`
	MediaType string `json:"media_type"`
	Bytes     int64  `json:"bytes"`
	Digest    string `json:"digest"`
}
type AttachmentSet struct{ items map[string]Attachment }

func NewAttachmentSet() AttachmentSet { return AttachmentSet{items: map[string]Attachment{}} }
func (s *AttachmentSet) Add(name, mediaType string, content []byte) (Attachment, error) {
	cleaned := filepath.Base(Compact(name))
	if cleaned == "." || cleaned == "" {
		return Attachment{}, Invalid("attachment name", "must be a file name")
	}
	if len(Compact(mediaType)) < 3 {
		return Attachment{}, Invalid("attachment media type", "must be specified")
	}
	if len(content) == 0 {
		return Attachment{}, Invalid("attachment content", "cannot be empty")
	}
	sum := sha256.Sum256(content)
	item := Attachment{Name: cleaned, MediaType: strings.ToLower(Compact(mediaType)), Bytes: int64(len(content)), Digest: hex.EncodeToString(sum[:])}
	s.items[strings.ToLower(cleaned)] = item
	return item, nil
}
func (s AttachmentSet) Get(name string) (Attachment, bool) {
	item, ok := s.items[strings.ToLower(filepath.Base(Compact(name)))]
	return item, ok
}
func (s AttachmentSet) TotalBytes() int64 {
	var total int64
	for _, item := range s.items {
		total += item.Bytes
	}
	return total
}
func (s AttachmentSet) Names() []string {
	names := make([]string, 0, len(s.items))
	for _, item := range s.items {
		names = append(names, item.Name)
	}
	sort.Strings(names)
	return names
}
func (s AttachmentSet) HasMediaPrefix(prefix string) bool {
	for _, item := range s.items {
		if strings.HasPrefix(item.MediaType, strings.ToLower(prefix)) {
			return true
		}
	}
	return false
}
func (s AttachmentSet) Remove(name string) bool {
	key := strings.ToLower(filepath.Base(Compact(name)))
	if _, ok := s.items[key]; !ok {
		return false
	}
	delete(s.items, key)
	return true
}
func (s AttachmentSet) Copy() AttachmentSet {
	copySet := NewAttachmentSet()
	for key, item := range s.items {
		copySet.items[key] = item
	}
	return copySet
}
