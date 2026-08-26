package irrig

import (
	"sync"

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
	cached, ok := s.journal.Cached()
	if !ok {
		return 0, model.ErrEmptySnapshot
	}
	snapshot := cached
	s.mu.Lock()
	defer s.mu.Unlock()
	recovered := 0
	for _, plan := range snapshot.Plans {
		s.rebuildLocked(plan)
		recovered++
	}
	for _, route := range snapshot.Routes {
		current, ok := s.routes[route.ZoneID]
		if ok && route.Version >= current.Version {
			s.routes[route.ZoneID] = route
		}
	}
	return recovered, nil
}
