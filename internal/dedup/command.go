package dedup

import (
	"sync"
	"time"
)

type CommandGate struct {
	mu   sync.Mutex
	done map[string]time.Time
}

func NewCommandGate() *CommandGate {
	return &CommandGate{done: make(map[string]time.Time)}
}

func (g *CommandGate) DoneWithin(zoneID string, window time.Duration, now time.Time) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	doneAt, ok := g.done[zoneID]
	if !ok {
		return false
	}
	if now.Sub(doneAt) > window {
		delete(g.done, zoneID)
		return false
	}
	return true
}

func (g *CommandGate) MarkDone(zoneID string, now time.Time) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.done[zoneID] = now
}

func (g *CommandGate) Clear(zoneID string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	delete(g.done, zoneID)
}
