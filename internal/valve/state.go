package valve

import (
	"sync"
	"time"
)

type ValveState struct {
	ZoneID      string
	Open        bool
	Version     uint64
	LastChanged time.Time
}

type Writeback struct {
	ZoneID   string
	Snapshot ValveState
	Table    map[string]ValveState
}

type stateTable struct {
	mu     sync.RWMutex
	states map[string]ValveState
}

func newStateTable() *stateTable {
	return &stateTable{states: make(map[string]ValveState)}
}

func (t *stateTable) Get(zoneID string) (ValveState, bool) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	state, ok := t.states[zoneID]
	return state, ok
}

func (t *stateTable) Put(state ValveState) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.states[state.ZoneID] = state
}

func (t *stateTable) Snapshot() map[string]ValveState {
	t.mu.RLock()
	defer t.mu.RUnlock()
	copied := make(map[string]ValveState, len(t.states))
	for zoneID, state := range t.states {
		copied[zoneID] = state
	}
	return copied
}

func (t *stateTable) Replace(entries map[string]ValveState) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.states = make(map[string]ValveState, len(entries))
	for zoneID, state := range entries {
		t.states[zoneID] = state
	}
}

func (t *stateTable) Count() int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return len(t.states)
}
