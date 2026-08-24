package irrig

import (
	"sort"

	"greenhouse/internal/model"
)

func (s *Scheduler) Records() []model.IrrigationRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	records := make([]model.IrrigationRecord, len(s.records))
	copy(records, s.records)
	return records
}

func (s *Scheduler) Completion(zoneID string) (model.IrrigationRecord, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	record, ok := s.completions[zoneID]
	return record, ok
}

func (s *Scheduler) RecentRecords(zoneID string, limit int) []model.IrrigationRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if limit <= 0 {
		limit = 10
	}
	var selected []model.IrrigationRecord
	for index := len(s.records) - 1; index >= 0 && len(selected) < limit; index-- {
		record := s.records[index]
		if record.ZoneID == zoneID {
			selected = append(selected, record)
		}
	}
	sort.Slice(selected, func(i, j int) bool { return selected[i].StartedAt.Before(selected[j].StartedAt) })
	return selected
}
