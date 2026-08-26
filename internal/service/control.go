package service

import "greenhouse/internal/model"

func (s *Service) ControlCycle() error {
	for _, zoneID := range s.Climate.ZoneIDs() {
		devices, err := s.Climate.Evaluate(zoneID)
		if err != nil {
			return err
		}
		if err := s.Climate.Apply(zoneID, devices); err != nil {
			return err
		}
		reading, err := s.readingFor(zoneID)
		if err != nil {
			continue
		}
		_ = s.Alarm.Scan(zoneID, *reading)
	}
	return nil
}

func (s *Service) readingFor(zoneID string) (*model.Reading, error) {
	return s.Sensor.Read(zoneID)
}
