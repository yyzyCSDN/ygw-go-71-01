package sensor

import (
	"sync"

	"greenhouse/internal/model"
)

type CalibStore struct {
	mu      sync.RWMutex
	entries map[string]model.Calibration
	version uint64
}

func NewCalibStore() *CalibStore {
	return &CalibStore{entries: make(map[string]model.Calibration), version: 1}
}

func (c *CalibStore) NextVersion() uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.version++
	return c.version
}

func (c *CalibStore) Add(entry model.Calibration) error {
	if err := entry.Validate(); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	current, ok := c.entries[entry.SensorID]
	if ok && current.Version >= entry.Version {
		return model.ErrVersionConflict
	}
	c.entries[entry.SensorID] = entry
	return nil
}

func (c *CalibStore) Rollback(sensorID string, version uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	current, ok := c.entries[sensorID]
	if ok && current.Version == version {
		delete(c.entries, sensorID)
	}
}

func (c *CalibStore) Lookup(sensorID string) (model.Calibration, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	entry, ok := c.entries[sensorID]
	if !ok {
		return model.Calibration{}, model.ErrUnknownSensor
	}
	return entry, nil
}

func (c *CalibStore) Count() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.entries)
}
