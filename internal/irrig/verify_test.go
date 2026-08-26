package irrig

import (
	"testing"
	"time"

	"greenhouse/internal/batch"
	"greenhouse/internal/model"
)

func TestIrrigRecoveryUsesLatestSnapshot(t *testing.T) {
	scheduler := NewScheduler(nil, nil)
	scheduler.BindZoneArea("zone-a", 1200)
	manager := batch.NewManager(scheduler, nil)
	scheduler.SetBatch(manager)
	stale := model.Snapshot{
		Version: 1,
		Plans: []model.CropPlan{
			{ZoneID: "zone-a", Crop: "old", MoistureTarget: 55, EvapFactor: 1, VolumePerM2: 3.5, IntervalHours: 8, Version: 1},
		},
	}
	scheduler.journal.Cache(stale)
	if _, err := manager.ReplacePlan("zone-a", "tomato", 55, 3.5, 1.0, 8); err != nil {
		t.Fatalf("replace: %v", err)
	}
	manager.NoteIrrigated("zone-a", time.Now().UTC().Add(-time.Hour))
	if _, err := scheduler.Recover(); err != nil {
		t.Fatalf("recover: %v", err)
	}
	route, ok := scheduler.Route("zone-a")
	if !ok {
		t.Fatal("route missing after recovery")
	}
	if route.Expired(time.Now().UTC()) {
		t.Fatal("already irrigated zone scheduled again after recovery")
	}
}
