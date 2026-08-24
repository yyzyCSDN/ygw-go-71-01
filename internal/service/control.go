package service

import (
	"errors"

	"greenhouse/internal/model"
)

func (s *Service) ControlCycle() error {
	for _, zoneID := range s.Climate.ZoneIDs() {
		devices, err := s.Climate.Evaluate(zoneID)
		if err != nil {
			// A single zone with no reading (e.g. its sensor has no data yet)
			// must not abort the whole climate loop — otherwise one empty
			// sensor would leave every other zone's temperature uncontrolled.
			if errors.Is(err, model.ErrNoReading) || errors.Is(err, model.ErrStaleReading) {
				continue
			}
			return err
		}
		if err := s.Climate.Apply(zoneID, devices); err != nil {
			return err
		}
		reading, err := s.readingFor(zoneID)
		if err != nil {
			continue
		}
		if reading == nil {
			continue
		}
		_ = s.Alarm.Scan(zoneID, *reading)
	}
	return nil
}

func (s *Service) readingFor(zoneID string) (*model.Reading, error) {
	return s.Sensor.Read(zoneID)
}
