package irrig

import (
	"sync"
	"time"

	"greenhouse/internal/model"
)

type RecoveryJournal struct {
	mu       sync.Mutex
	snapshot model.Snapshot
	has      bool
}

func NewRecoveryJournal() *RecoveryJournal {
	return &RecoveryJournal{}
}

func (j *RecoveryJournal) Cache(snapshot model.Snapshot) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.snapshot = snapshot
	j.has = true
}

func (j *RecoveryJournal) Cached() (model.Snapshot, bool) {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.snapshot, j.has
}

func (s *Scheduler) JournalCached() bool {
	_, ok := s.journal.Cached()
	return ok
}

func (s *Scheduler) Recover() (int, error) {
	snapshot, err := s.batch.Snapshot()
	if err != nil {
		return 0, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	recovered := 0
	for _, plan := range snapshot.Plans {
		if err := plan.Validate(); err != nil {
			continue
		}
		s.rebuildLocked(plan)
		recovered++
	}
	for _, route := range snapshot.Routes {
		current, ok := s.routes[route.ZoneID]
		if ok && route.Version >= current.Version {
			s.routes[route.ZoneID] = route
		}
	}
	now := time.Now().UTC()
	for zoneID, doneAt := range snapshot.IrrigatedAt {
		route, ok := s.routes[zoneID]
		if !ok {
			continue
		}
		route.NextRun = doneAt.Add(time.Duration(route.IntervalHours) * time.Hour)
		if route.NextRun.Before(now) {
			route.NextRun = now
		}
		s.routes[zoneID] = route
	}
	s.journal.Cache(snapshot)
	return recovered, nil
}
