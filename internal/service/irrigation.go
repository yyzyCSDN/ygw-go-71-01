package service

import (
	"time"

	"greenhouse/internal/dedup"
)

func (s *Service) IrrigationCycle() (int, error) {
	irrigated := 0
	now := time.Now().UTC()
	for _, zoneID := range s.Climate.ZoneIDs() {
		reading, err := s.Sensor.Read(zoneID)
		if err != nil {
			continue
		}
		if reading == nil {
			// No reading available for this zone; skip it rather than
			// dereferencing a nil pointer and panicking.
			continue
		}
		due, err := s.Irrig.ScheduleFromMoisture(*reading)
		if err != nil {
			return irrigated, err
		}
		if len(due) == 0 {
			continue
		}
		key := dedup.Key(zoneID, "irrigate", "")
		if s.Dedup.Seen(key, now) {
			continue
		}
		s.Dedup.Mark(key, now)
		record, err := s.Irrig.Irrigate(zoneID)
		if err != nil {
			return irrigated, err
		}
		s.Batch.NoteIrrigated(zoneID, record.FinishedAt)
		irrigated++
	}
	if _, err := s.Irrig.SyncSchedToBatch(); err != nil {
		return irrigated, err
	}
	return irrigated, nil
}
