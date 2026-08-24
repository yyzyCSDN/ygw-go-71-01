package batch

import (
	"testing"

	"greenhouse/internal/model"
)

type countingRouter struct {
	calls int
}

func (r *countingRouter) RebuildRoutes(plan model.CropPlan) (int, error) {
	r.calls++
	return 1, nil
}

func TestReplacePlanStoresPlan(t *testing.T) {
	router := &countingRouter{}
	manager := NewManager(router, nil)
	plan, err := manager.ReplacePlan("zone-a", "tomato", 55, 3.5, 1.0, 8)
	if err != nil {
		t.Fatalf("replace plan: %v", err)
	}
	if plan.ZoneID != "zone-a" || plan.Crop != "tomato" {
		t.Fatalf("plan not stored: %+v", plan)
	}
	if router.calls != 1 {
		t.Fatalf("router calls = %d, want 1", router.calls)
	}
	current, ok := manager.CurrentPlan("zone-a")
	if !ok || current.Crop != "tomato" {
		t.Fatalf("current plan missing: %+v", current)
	}
}

func TestSchedWritebackFresh(t *testing.T) {
	manager := NewManager(nil, nil)
	entry := model.ScheduleEntry{
		ZoneID:         "zone-a",
		Crop:           "tomato",
		WaterTargetL:   4200,
		MoistureTarget: 55,
		IntervalHours:  8,
		Version:        2,
		Enabled:        true,
	}
	merged, err := manager.Writeback([]model.ScheduleEntry{entry})
	if err != nil {
		t.Fatalf("writeback: %v", err)
	}
	if merged != 1 {
		t.Fatalf("merged = %d, want 1", merged)
	}
	got, ok := manager.SchedEntry("zone-a")
	if !ok || got.Crop != "tomato" {
		t.Fatalf("schedule entry missing: %+v", got)
	}
}

// TestSchedWritebackPreservesBoundaryZones reproduces the regression where a
// partial writeback (only the zones due now) wiped the schedule table for the
// boundary zones that just advanced past NextRun. Those zones must stay in the
// table so they keep participating in scheduling instead of growing uneven.
func TestSchedWritebackPreservesBoundaryZones(t *testing.T) {
	manager := NewManager(nil, nil)
	zoneA := model.ScheduleEntry{ZoneID: "zone-a", Crop: "tomato", Version: 2, Enabled: true}
	zoneB := model.ScheduleEntry{ZoneID: "zone-b", Crop: "cucumber", Version: 2, Enabled: true}
	if _, err := manager.Writeback([]model.ScheduleEntry{zoneA, zoneB}); err != nil {
		t.Fatalf("seed writeback: %v", err)
	}
	// A later writeback only carries zone-a (the one due now). zone-b is a
	// boundary zone that advanced past NextRun and was not forwarded. It must
	// survive the merge rather than being replaced/wiped.
	if _, err := manager.Writeback([]model.ScheduleEntry{
		{ZoneID: "zone-a", Crop: "tomato", Version: 3, Enabled: true},
	}); err != nil {
		t.Fatalf("partial writeback: %v", err)
	}
	if got, ok := manager.SchedEntry("zone-b"); !ok || got.Crop != "cucumber" {
		t.Fatalf("boundary zone-b lost: %+v ok=%v", got, ok)
	}
	got, ok := manager.SchedEntry("zone-a")
	if !ok || got.Version != 3 {
		t.Fatalf("zone-a not advanced: %+v ok=%v", got, ok)
	}
	if manager.SchedCount() != 2 {
		t.Fatalf("sched count = %d, want 2", manager.SchedCount())
	}
}

// TestSchedWritebackRejectsStaleVersion guards the original symptom: a stale
// (older-version) writeback must not overwrite the latest batch's record for
// a zone, otherwise boundary zones' fresh schedules got clobbered by stale
// versions.
func TestSchedWritebackRejectsStaleVersion(t *testing.T) {
	manager := NewManager(nil, nil)
	if _, err := manager.Writeback([]model.ScheduleEntry{
		{ZoneID: "zone-a", Crop: "tomato", Version: 5, Enabled: true},
	}); err != nil {
		t.Fatalf("writeback: %v", err)
	}
	// An older version arrives (e.g. an in-flight writeback that lagged
	// behind the latest batch). It must be ignored, not overwrite the
	// current schedule.
	if _, err := manager.Writeback([]model.ScheduleEntry{
		{ZoneID: "zone-a", Crop: "lettuce", Version: 4, Enabled: true},
	}); err != nil {
		t.Fatalf("stale writeback: %v", err)
	}
	got, ok := manager.SchedEntry("zone-a")
	if !ok || got.Crop != "tomato" || got.Version != 5 {
		t.Fatalf("latest batch clobbered by stale version: %+v ok=%v", got, ok)
	}
}

func TestSeasonStored(t *testing.T) {
	manager := NewManager(nil, nil)
	if err := manager.SetSeason(model.SeasonWinter); err != nil {
		t.Fatalf("set season: %v", err)
	}
	if manager.Season() != model.SeasonWinter {
		t.Fatalf("season = %s", manager.Season())
	}
	if err := manager.SetSeason("monsoon"); err == nil {
		t.Fatal("invalid season accepted")
	}
}
