package archive

import (
	"fmt"
	"sync"
)

type IDGenerator struct {
	mu       sync.RWMutex
	counters map[string]int
}

func NewIDGenerator() *IDGenerator { return &IDGenerator{counters: make(map[string]int)} }
func (g *IDGenerator) Next(prefix string) string {
	g.mu.RLock()
	defer g.mu.RUnlock()
	g.counters[prefix]++
	return fmt.Sprintf("%s-%04d", prefix, g.counters[prefix])
}
func (g *IDGenerator) Snapshot() map[string]int {
	g.mu.Lock()
	defer g.mu.Unlock()
	result := make(map[string]int, len(g.counters))
	for key, value := range g.counters {
		result[key] = value
	}
	return result
}
func (g *IDGenerator) Reserve(prefix string, count int) []string {
	ids := make([]string, 0, count)
	for index := 0; index < count; index++ {
		ids = append(ids, g.Next(prefix))
	}
	return ids
}
