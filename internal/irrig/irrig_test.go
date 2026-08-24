package irrig

import (
	"testing"
	"time"

	"greenhouse/internal/model"
)

func TestRebuildRoutes(t *testing.T) {
	scheduler := NewScheduler(nil, nil)
	scheduler.BindZoneArea("zone-a", 1200)
	plan := model.CropPlan{
		ZoneID:         "zone-a",
		Crop:           "tomato",
		MoistureTarget: 55,
		EvapFactor:     1.0,
		VolumePerM2:    3.5,
		IntervalHours:  8,
		Version:        1,
	}
	rebuilt, err := scheduler.RebuildRoutes(plan)
	if err != nil {
		t.Fatalf("rebuild: %v", err)
	}
	if rebuilt != 1 {
		t.Fatalf("rebuilt = %d, want 1", rebuilt)
	}
	entry, ok := scheduler.Route("zone-a")
	if !ok {
		t.Fatal("route missing")
	}
	if entry.Crop != "tomato" || !entry.Enabled {
		t.Fatalf("route not built correctly: %+v", entry)
	}
}

func TestScheduleFromMoisture(t *testing.T) {
	scheduler := NewScheduler(nil, nil)
	scheduler.BindZoneArea("zone-a", 1200)
	plan := model.CropPlan{
		ZoneID:         "zone-a",
		Crop:           "tomato",
		MoistureTarget: 55,
		EvapFactor:     1.0,
		VolumePerM2:    3.5,
		IntervalHours:  8,
		Version:        1,
	}
	if _, err := scheduler.RebuildRoutes(plan); err != nil {
		t.Fatalf("rebuild: %v", err)
	}
	due, err := scheduler.ScheduleFromMoisture(model.Reading{ZoneID: "zone-a", SoilMoisture: 30, TakenAt: time.Now().UTC()})
	if err != nil {
		t.Fatalf("schedule: %v", err)
	}
	if len(due) != 1 {
		t.Fatalf("due = %d, want 1", len(due))
	}
	due, err = scheduler.ScheduleFromMoisture(model.Reading{ZoneID: "zone-a", SoilMoisture: 70, TakenAt: time.Now().UTC()})
	if err != nil {
		t.Fatalf("schedule: %v", err)
	}
	if len(due) != 0 {
		t.Fatalf("due = %d, want 0", len(due))
	}
}
