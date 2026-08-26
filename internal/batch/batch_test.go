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
