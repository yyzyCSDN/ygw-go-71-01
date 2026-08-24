package sensor

import (
	"math"
	"sync"
	"time"

	"greenhouse/internal/model"
)

type CalibSubscriber interface {
	OnCalibration(model.Calibration) error
}

type Sensor struct {
	mu          sync.RWMutex
	registry    *registry
	calib       *CalibStore
	maxAge      time.Duration
	zoneSensors map[string]string
	subscribers []CalibSubscriber
	history     []model.Calibration
}

func NewSensor(maxAge time.Duration) *Sensor {
	return &Sensor{
		registry:    newRegistry(),
		calib:       NewCalibStore(),
		maxAge:      maxAge,
		zoneSensors: make(map[string]string),
	}
}

func (s *Sensor) Bind(zoneID, sensorID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.zoneSensors[zoneID] = sensorID
}

func (s *Sensor) Subscribe(sub CalibSubscriber) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.subscribers = append(s.subscribers, sub)
}

func (s *Sensor) Register(reading model.Reading) {
	s.registry.Put(reading)
}

func (s *Sensor) Calibrate(sensorID string, slope, offset float64) (model.Calibration, error) {
	entry := model.Calibration{
		SensorID:     sensorID,
		Slope:        slope,
		Offset:       offset,
		CalibratedAt: time.Now().UTC(),
		Version:      s.calib.NextVersion(),
	}
	if err := s.calib.Add(entry); err != nil {
		return model.Calibration{}, err
	}
	s.mu.RLock()
	subscribers := append([]CalibSubscriber(nil), s.subscribers...)
	s.mu.RUnlock()
	for _, sub := range subscribers {
		if err := sub.OnCalibration(entry); err != nil {
			s.calib.Rollback(sensorID, entry.Version)
			return model.Calibration{}, err
		}
	}
	s.mu.Lock()
	s.history = append(s.history, entry)
	if len(s.history) > 50 {
		s.history = s.history[len(s.history)-50:]
	}
	s.mu.Unlock()
	return entry, nil
}

func (s *Sensor) CalibrationHistory(sensorID string, limit int) []model.Calibration {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if limit <= 0 {
		limit = 10
	}
	selected := make([]model.Calibration, 0, limit)
	for index := len(s.history) - 1; index >= 0 && len(selected) < limit; index-- {
		entry := s.history[index]
		if sensorID != "" && entry.SensorID != sensorID {
			continue
		}
		selected = append(selected, entry)
	}
	reversed := make([]model.Calibration, len(selected))
	for index := range selected {
		reversed[len(selected)-1-index] = selected[index]
	}
	return reversed
}

func (s *Sensor) Read(zoneID string) (*model.Reading, error) {
	if zoneID == "" {
		return nil, model.ErrZoneRequired
	}
	sensorID, ok := s.sensorIDForZone(zoneID)
	if !ok {
		// No sensor bound for this zone: return an explicit empty result so
		// callers never receive a nil pointer they might dereference.
		return nil, model.ErrNoReading
	}
	raw, ok := s.registry.Get(sensorID)
	if !ok {
		return nil, model.ErrNoReading
	}
	now := time.Now().UTC()
	if s.maxAge > 0 && raw.IsStale(now, s.maxAge) {
		return nil, model.ErrStaleReading
	}
	calib, err := s.calib.Lookup(sensorID)
	if err != nil {
		return nil, err
	}
	temp := calib.Apply(raw.TempC)
	humidity := calib.Apply(raw.HumidityPct)
	if !isFinite(temp) || !isFinite(humidity) {
		return nil, model.ErrNoReading
	}
	reading := &model.Reading{
		SensorID:     sensorID,
		ZoneID:       zoneID,
		TempC:        temp,
		HumidityPct:  humidity,
		CO2Ppm:       raw.CO2Ppm,
		SoilMoisture: raw.SoilMoisture,
		EvapRate:     raw.EvapRate,
		TakenAt:      raw.TakenAt,
		CalibVersion: calib.Version,
	}
	return reading, nil
}

func (s *Sensor) sensorIDForZone(zoneID string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sensorID, ok := s.zoneSensors[zoneID]
	return sensorID, ok
}

func (s *Sensor) ReadingCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.registry.Count()
}

func (s *Sensor) CalibrationCount() int {
	return s.calib.Count()
}

func isFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
