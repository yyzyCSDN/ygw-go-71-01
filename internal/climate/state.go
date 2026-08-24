package climate

import (
	"sort"
	"sync"

	"greenhouse/internal/model"
)

type ZoneState struct {
	ZoneID      string
	Season      model.Season
	Mode        string
	Devices     model.Devices
	Degraded    bool
	LastTemp    float64
	LastHumidity float64
}

type stateTable struct {
	mu     sync.RWMutex
	states map[string]ZoneState
}

func newStateTable() *stateTable {
	return &stateTable{states: make(map[string]ZoneState)}
}

func (t *stateTable) Get(zoneID string) (ZoneState, bool) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	state, ok := t.states[zoneID]
	return state, ok
}

func (t *stateTable) Put(state ZoneState) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.states[state.ZoneID] = state
}

func (t *stateTable) All() []ZoneState {
	t.mu.RLock()
	defer t.mu.RUnlock()
	states := make([]ZoneState, 0, len(t.states))
	for _, state := range t.states {
		states = append(states, state)
	}
	sort.Slice(states, func(i, j int) bool { return states[i].ZoneID < states[j].ZoneID })
	return states
}

func (t *stateTable) Count() int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return len(t.states)
}
