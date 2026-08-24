package alarm

import (
	"fmt"
	"sync"

	"greenhouse/internal/model"
)

type Thresholds struct {
	TempMin     float64
	HumidityMax float64
	MoistureMin float64
}

type Monitor struct {
	mu         sync.Mutex
	notifier   *Notifier
	thresholds map[string]Thresholds
}

func NewMonitor(notifier *Notifier) *Monitor {
	return &Monitor{notifier: notifier, thresholds: make(map[string]Thresholds)}
}

func (m *Monitor) SetThresholds(zoneID string, thresholds Thresholds) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.thresholds[zoneID] = thresholds
}

func (m *Monitor) Scan(zoneID string, reading model.Reading) error {
	m.mu.Lock()
	thresholds, ok := m.thresholds[zoneID]
	m.mu.Unlock()
	if !ok {
		return model.ErrUnknownZone
	}
	if reading.TempC < thresholds.TempMin {
		return m.notifier.Send(zoneID, "low_temp", fmt.Sprintf("temp %.1f below %.1f", reading.TempC, thresholds.TempMin))
	}
	if reading.SoilMoisture < thresholds.MoistureMin {
		return m.notifier.Send(zoneID, "low_moisture", fmt.Sprintf("moisture %.1f below %.1f", reading.SoilMoisture, thresholds.MoistureMin))
	}
	if reading.HumidityPct > thresholds.HumidityMax {
		return m.notifier.Send(zoneID, "high_humidity", fmt.Sprintf("humidity %.1f above %.1f", reading.HumidityPct, thresholds.HumidityMax))
	}
	return nil
}
