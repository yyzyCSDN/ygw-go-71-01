package sensor

import (
	"sync"

	"greenhouse/internal/model"
)

type registry struct {
	mu       sync.RWMutex
	readings map[string]model.Reading
}

func newRegistry() *registry {
	return &registry{readings: make(map[string]model.Reading)}
}

func (r *registry) Put(reading model.Reading) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.readings[reading.SensorID] = reading
}

func (r *registry) Get(sensorID string) (model.Reading, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	reading, ok := r.readings[sensorID]
	return reading, ok
}

func (r *registry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.readings)
}
