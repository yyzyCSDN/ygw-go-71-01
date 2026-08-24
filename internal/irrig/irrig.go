package irrig

import (
	"fmt"
	"sync"
	"time"

	"greenhouse/internal/dedup"
	"greenhouse/internal/model"
	"greenhouse/internal/valve"
)

type ValveController interface {
	Open(zoneID string) (*valve.Session, error)
	Close(session *valve.Session) error
	ApplyWriteback(valve.Writeback) error
	WritebackDone(zoneID string, record model.IrrigationRecord) error
	OpenCount() int
	Capture() map[string]valve.ValveState
	State(zoneID string) (valve.ValveState, bool)
}

type BatchSource interface {
	Snapshot() (model.Snapshot, error)
	Writeback(entries []model.ScheduleEntry) (int, error)
}

type Scheduler struct {
	mu        sync.RWMutex
	routes    map[string]model.ScheduleEntry
	records   []model.IrrigationRecord
	completions map[string]model.IrrigationRecord
	pending   map[string]bool
	areas     map[string]float64
	snapshots map[string]map[string]valve.ValveState
	valves    ValveController
	batch     BatchSource
	journal   *RecoveryJournal
	gate      *dedup.CommandGate
	nextID    uint64
}

func NewScheduler(valves ValveController, batch BatchSource) *Scheduler {
	return &Scheduler{
		routes:    make(map[string]model.ScheduleEntry),
		completions: make(map[string]model.IrrigationRecord),
		pending:   make(map[string]bool),
		areas:     make(map[string]float64),
		snapshots: make(map[string]map[string]valve.ValveState),
		valves:    valves,
		batch:     batch,
		journal:   NewRecoveryJournal(),
		gate:      dedup.NewCommandGate(),
		nextID:    1,
	}
}

func (s *Scheduler) BindZoneArea(zoneID string, areaM2 float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.areas[zoneID] = areaM2
}

func (s *Scheduler) RebuildRoutes(plan model.CropPlan) (int, error) {
	if err := plan.Validate(); err != nil {
		return 0, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.rebuildLocked(plan), nil
}

func (s *Scheduler) rebuildLocked(plan model.CropPlan) int {
	current, ok := s.routes[plan.ZoneID]
	version := uint64(1)
	if ok {
		version = current.Version + 1
	}
	area := s.areas[plan.ZoneID]
	entry := model.ScheduleEntry{
		ZoneID:         plan.ZoneID,
		Crop:           plan.Crop,
		WaterTargetL:   plan.VolumePerM2 * area * plan.EvapFactor,
		MoistureTarget: plan.MoistureTarget,
		IntervalHours:  plan.IntervalHours,
		NextRun:        time.Now().UTC(),
		Version:        version,
		Enabled:        true,
	}
	s.routes[plan.ZoneID] = entry
	return 1
}

func (s *Scheduler) Irrigate(zoneID string) (model.IrrigationRecord, error) {
	s.mu.RLock()
	route, ok := s.routes[zoneID]
	s.mu.RUnlock()
	if !ok || !route.Enabled {
		return model.IrrigationRecord{}, model.ErrUnknownZone
	}
	if s.gate.DoneWithin(zoneID, time.Duration(route.IntervalHours)*time.Hour, time.Now().UTC()) {
		return model.IrrigationRecord{}, model.ErrDuplicate
	}
	if !s.claimZone(zoneID) {
		return model.IrrigationRecord{}, model.ErrNotReady
	}
	session, err := s.valves.Open(zoneID)
	if err != nil {
		s.releaseZone(zoneID)
		return model.IrrigationRecord{}, err
	}
	s.captureFor(zoneID)
	started := time.Now().UTC()
	defer func() {
		if closeErr := s.valves.Close(session); closeErr != nil {
			s.record(started, zoneID, route.WaterTargetL, "failed")
			s.gate.Clear(zoneID)
		}
	}()
	record := s.record(started, zoneID, route.WaterTargetL, "done")
	if err := s.Complete(zoneID, record); err != nil {
		s.releaseZone(zoneID)
		return model.IrrigationRecord{}, err
	}
	if err := s.CommitWriteback(zoneID); err != nil {
		s.releaseZone(zoneID)
		return model.IrrigationRecord{}, err
	}
	s.releaseZone(zoneID)
	s.advanceRoute(zoneID, route.IntervalHours)
	return record, nil
}

func (s *Scheduler) Complete(zoneID string, record model.IrrigationRecord) error {
	if record.ZoneID == "" {
		record.ZoneID = zoneID
	}
	now := time.Now().UTC()
	if err := s.valves.WritebackDone(zoneID, record); err != nil {
		s.completions[zoneID] = model.IrrigationRecord{
			ID:         record.ID,
			ZoneID:     zoneID,
			StartedAt:  record.StartedAt,
			FinishedAt: now,
			VolumeL:    record.VolumeL,
			Status:     "failed",
		}
		return fmt.Errorf("complete %s: %w", zoneID, err)
	}
	s.completions[zoneID] = record
	s.gate.MarkDone(zoneID, now)
	return nil
}

func (s *Scheduler) CommitWriteback(zoneID string) error {
	s.invalidateSnapshot(zoneID)
	state, ok := s.valves.State(zoneID)
	if !ok {
		return model.ErrUnknownZone
	}
	writeback := valve.Writeback{ZoneID: zoneID, Snapshot: state}
	return s.valves.ApplyWriteback(writeback)
}

func (s *Scheduler) captureFor(zoneID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.snapshots[zoneID] = s.valves.Capture()
}

func (s *Scheduler) invalidateSnapshot(zoneID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.snapshots, zoneID)
}

func (s *Scheduler) claimZone(zoneID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pending[zoneID] {
		return false
	}
	s.pending[zoneID] = true
	return true
}

func (s *Scheduler) releaseZone(zoneID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.pending, zoneID)
}

func (s *Scheduler) SyncSchedToBatch() (int, error) {
	if s.batch == nil {
		return 0, model.ErrNotReady
	}
	// Forward the full schedule so every zone — including boundary zones
	// that just advanced past NextRun — is merged back into the batch's
	// schedule table. Filtering down to only Expired entries drops the
	// non-due boundary zones, and the batch's old full-replace writeback
	// then wiped them, so they no longer participated in scheduling and
	// growth grew uneven. The writeback now merges by version, but we
	// still send the complete set so nothing is silently dropped.
	entries := s.Routes()
	return s.batch.Writeback(entries)
}

func (s *Scheduler) record(started time.Time, zoneID string, volumeL float64, status string) model.IrrigationRecord {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec := model.IrrigationRecord{
		ID:         fmt.Sprintf("irr-%d", s.nextID),
		ZoneID:     zoneID,
		StartedAt:  started,
		FinishedAt: time.Now().UTC(),
		VolumeL:    volumeL,
		Status:     status,
	}
	s.nextID++
	s.records = append(s.records, rec)
	return rec
}
