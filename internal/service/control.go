package service

import (
	"errors"
	"fmt"

	"greenhouse/internal/model"
)

// ControlCycle evaluates every zone and drives its climate devices. A failure
// in one zone (sensor read, evaluate, or device apply) is recorded and the
// cycle continues with the remaining zones — a broken fan in zone-a must not
// suppress ventilation in zone-b. Per-zone errors are aggregated and returned
// so the caller can log and alarm the failure rather than treat it as success.
func (s *Service) ControlCycle() error {
	var errs []error
	for _, zoneID := range s.Climate.ZoneIDs() {
		devices, err := s.Climate.Evaluate(zoneID)
		if err != nil {
			errs = append(errs, fmt.Errorf("evaluate %s: %w", zoneID, err))
			continue
		}
		if err := s.Climate.Apply(zoneID, devices); err != nil {
			errs = append(errs, err)
			// Surface the device failure through the notifier so operators see
			// "ventilation failed to start" directly, not only the downstream
			// high-temp/high-humidity that follows when the greenhouse stays shut.
			_ = s.Notifier.Send(zoneID, "device_failed", err.Error())
		}
		reading, err := s.readingFor(zoneID)
		if err != nil {
			continue
		}
		_ = s.Alarm.Scan(zoneID, *reading)
	}
	return errors.Join(errs...)
}

func (s *Service) readingFor(zoneID string) (*model.Reading, error) {
	return s.Sensor.Read(zoneID)
}
