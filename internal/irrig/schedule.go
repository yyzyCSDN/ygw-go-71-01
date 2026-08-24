package irrig

import (
	"sort"
	"time"

	"greenhouse/internal/model"
)

func (s *Scheduler) Route(zoneID string) (model.ScheduleEntry, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entry, ok := s.routes[zoneID]
	return entry, ok
}

func (s *Scheduler) RouteCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.routes)
}

func (s *Scheduler) Routes() []model.ScheduleEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entries := make([]model.ScheduleEntry, 0, len(s.routes))
	for _, entry := range s.routes {
		entries = append(entries, entry)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].ZoneID < entries[j].ZoneID })
	return entries
}

func (s *Scheduler) ScheduleFromMoisture(reading model.Reading) ([]model.ScheduleEntry, error) {
	if reading.ZoneID == "" {
		return nil, model.ErrZoneRequired
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	var due []model.ScheduleEntry
	entry, ok := s.routes[reading.ZoneID]
	if !ok || !entry.Enabled {
		return due, nil
	}
	if !entry.Expired(time.Now().UTC()) {
		return due, nil
	}
	if reading.BelowMoisture(entry.MoistureTarget) {
		due = append(due, entry)
	}
	return due, nil
}

func (s *Scheduler) advanceRoute(zoneID string, intervalHours int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.routes[zoneID]
	if !ok {
		return
	}
	entry.NextRun = time.Now().UTC().Add(time.Duration(intervalHours) * time.Hour)
	s.routes[zoneID] = entry
}
