package archive

import (
	"sort"
	"strings"
)

type KeywordSet struct{ values map[string]string }

func NewKeywordSet() KeywordSet { return KeywordSet{values: map[string]string{}} }
func (s *KeywordSet) Add(value string) bool {
	display := Compact(value)
	key := strings.ToLower(display)
	if len(key) < 2 {
		return false
	}
	if _, exists := s.values[key]; exists {
		return false
	}
	s.values[key] = display
	return true
}
func (s *KeywordSet) Remove(value string) bool {
	key := strings.ToLower(Compact(value))
	if _, exists := s.values[key]; !exists {
		return false
	}
	delete(s.values, key)
	return true
}
func (s KeywordSet) Contains(value string) bool {
	_, ok := s.values[strings.ToLower(Compact(value))]
	return ok
}
func (s KeywordSet) Values() []string {
	values := make([]string, 0, len(s.values))
	for _, value := range s.values {
		values = append(values, value)
	}
	sort.Strings(values)
	return values
}
func (s KeywordSet) Intersect(other KeywordSet) []string {
	shared := []string{}
	for key, value := range s.values {
		if _, ok := other.values[key]; ok {
			shared = append(shared, value)
		}
	}
	sort.Strings(shared)
	return shared
}
func (s KeywordSet) Score(query []string) int {
	total := 0
	for _, term := range query {
		if s.Contains(term) {
			total++
		}
	}
	return total
}
func (s KeywordSet) String() string { return strings.Join(s.Values(), ", ") }
func KeywordSetFrom(values []string) KeywordSet {
	set := NewKeywordSet()
	for _, value := range values {
		set.Add(value)
	}
	return set
}
