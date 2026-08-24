package dedup

import (
	"sync"
	"time"

	"github.com/cespare/xxhash/v2"
)

type Dedup struct {
	mu     sync.Mutex
	window time.Duration
	seen   map[uint64]time.Time
}

func New(window time.Duration) *Dedup {
	return &Dedup{window: window, seen: make(map[uint64]time.Time)}
}

func Key(zoneID, action, args string) uint64 {
	hasher := xxhash.New()
	_, _ = hasher.WriteString(zoneID)
	_, _ = hasher.WriteString(action)
	_, _ = hasher.WriteString(args)
	return hasher.Sum64()
}

func (d *Dedup) Seen(key uint64, now time.Time) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	seenAt, ok := d.seen[key]
	if !ok {
		return false
	}
	if now.Sub(seenAt) > d.window {
		delete(d.seen, key)
		return false
	}
	return true
}

func (d *Dedup) Mark(key uint64, now time.Time) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.seen[key] = now
}

func (d *Dedup) Clear(key uint64) {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.seen, key)
}

func (d *Dedup) Size() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.seen)
}
