package batch

import (
	"sort"
	"sync"
	"time"

	"greenhouse/internal/model"
)

type RouteBuilder interface {
	RebuildRoutes(model.CropPlan) (int, error)
}

type SeasonHandler interface {
	SetSeason(model.Season) error
}

type Manager struct {
	mu        sync.Mutex
	plans     map[string]model.CropPlan
	revisions map[string][]model.CropPlan
	sched     map[string]model.ScheduleEntry
	irrigated map[string]time.Time
	log       *RotationLog
	router    RouteBuilder
	season    model.Season
	climate   SeasonHandler
	version   uint64
}

func NewManager(router RouteBuilder, climate SeasonHandler) *Manager {
	return &Manager{
		plans:     make(map[string]model.CropPlan),
		revisions: make(map[string][]model.CropPlan),
		sched:     make(map[string]model.ScheduleEntry),
		irrigated: make(map[string]time.Time),
		log:       NewRotationLog(),
		router:    router,
		season:    model.SeasonSpring,
		climate:   climate,
		version:   1,
	}
}

func (m *Manager) ReplacePlan(zoneID, crop string, moistureTarget, volumePerM2, evapFactor float64, intervalHours int) (model.CropPlan, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	previous, hadPrevious := m.plans[zoneID]
	next := model.CropPlan{
		ZoneID:         zoneID,
		Crop:           crop,
		MoistureTarget: moistureTarget,
		EvapFactor:     evapFactor,
		VolumePerM2:    volumePerM2,
		IntervalHours:  intervalHours,
	}.WithVersion(m.nextVersionLocked(), time.Now().UTC())
	if err := next.Validate(); err != nil {
		return model.CropPlan{}, err
	}
	m.plans[zoneID] = next
	rebuilt, err := m.router.RebuildRoutes(next)
	if err != nil {
		if hadPrevious {
			m.plans[zoneID] = previous
		} else {
			delete(m.plans, zoneID)
		}
		return model.CropPlan{}, err
	}
	if rebuilt < 1 {
		if hadPrevious {
			m.plans[zoneID] = previous
		} else {
			delete(m.plans, zoneID)
		}
		return model.CropPlan{}, model.ErrNotReady
	}
	m.revisions[zoneID] = append(m.revisions[zoneID], next)
	m.log.Record(next)
	return next, nil
}

func (m *Manager) CurrentPlan(zoneID string) (model.CropPlan, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	plan, ok := m.plans[zoneID]
	return plan, ok
}

func (m *Manager) PlanCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.plans)
}

func (m *Manager) AllPlans() []model.CropPlan {
	m.mu.Lock()
	defer m.mu.Unlock()
	return clonePlans(m.plans)
}

func (m *Manager) SetSeason(season model.Season) error {
	if _, err := model.ParseSeason(string(season)); err != nil {
		return err
	}
	if m.climate != nil {
		if err := m.climate.SetSeason(season); err != nil {
			return err
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.season == season {
		return nil
	}
	m.season = season
	m.version++
	return nil
}

func (m *Manager) Season() model.Season {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.season
}

func (m *Manager) NoteIrrigated(zoneID string, at time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.irrigated[zoneID] = at
}

func (m *Manager) Writeback(entries []model.ScheduleEntry) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.sched == nil {
		m.sched = make(map[string]model.ScheduleEntry)
	}
	applied := 0
	for _, entry := range entries {
		current, ok := m.sched[entry.ZoneID]
		// Merge by version: keep the latest batch's record for a zone and
		// never let a stale writeback clobber it. Zones absent from this
		// writeback (e.g. boundary zones that just advanced past NextRun)
		// are preserved rather than wiped.
		if ok && entry.Version < current.Version {
			continue
		}
		m.sched[entry.ZoneID] = entry
		applied++
	}
	return applied, nil
}

func (m *Manager) SchedCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.sched)
}

func (m *Manager) SchedEntry(zoneID string) (model.ScheduleEntry, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	entry, ok := m.sched[zoneID]
	return entry, ok
}

func (m *Manager) Snapshot() (model.Snapshot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	snapshot := model.Snapshot{
		Version:     m.version,
		TakenAt:     time.Now().UTC(),
		Routes:      cloneSched(m.sched),
		IrrigatedAt: cloneIrrigated(m.irrigated),
		Plans:       clonePlans(m.plans),
	}
	if snapshot.IsEmpty() {
		return model.Snapshot{}, model.ErrEmptySnapshot
	}
	sort.Slice(snapshot.Routes, func(i, j int) bool { return snapshot.Routes[i].ZoneID < snapshot.Routes[j].ZoneID })
	sort.Slice(snapshot.Plans, func(i, j int) bool { return snapshot.Plans[i].ZoneID < snapshot.Plans[j].ZoneID })
	return snapshot, nil
}

func (m *Manager) RecentRotations(zoneID string, limit int) []model.CropPlan {
	m.mu.Lock()
	defer m.mu.Unlock()
	if limit <= 0 {
		limit = 10
	}
	events := m.log.Events()
	selected := make([]model.CropPlan, 0, limit)
	for index := len(events) - 1; index >= 0 && len(selected) < limit; index-- {
		event := events[index]
		if event.ZoneID != zoneID {
			continue
		}
		selected = append(selected, event)
	}
	for left, right := 0, len(selected)-1; left < right; left, right = left+1, right-1 {
		selected[left], selected[right] = selected[right], selected[left]
	}
	return selected
}

func (m *Manager) nextVersionLocked() uint64 {
	m.version++
	return m.version
}
