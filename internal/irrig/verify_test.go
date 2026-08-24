package irrig

import (
	"testing"

	"greenhouse/internal/batch"
)

func TestIrrigRoutesToNewZone(t *testing.T) {
	scheduler := NewScheduler(nil, nil)
	scheduler.BindZoneArea("zone-a", 1200)
	manager := batch.NewManager(scheduler, nil)
	scheduler.SetBatch(manager)
	first, err := manager.ReplacePlan("zone-a", "cucumber", 50, 3.5, 1.0, 8)
	if err != nil {
		t.Fatalf("first plan: %v", err)
	}
	if first.Crop != "cucumber" {
		t.Fatalf("first crop = %s", first.Crop)
	}
	if _, err := manager.ReplacePlan("zone-a", "tomato", 55, 3.5, 1.0, 8); err != nil {
		t.Fatalf("rotate: %v", err)
	}
	entry, ok := scheduler.Route("zone-a")
	if !ok {
		t.Fatal("route missing after rotation")
	}
	if entry.Crop != "tomato" {
		t.Fatalf("route crop = %s, want tomato", entry.Crop)
	}
	if entry.MoistureTarget != 55 {
		t.Fatalf("moisture target = %v, want 55", entry.MoistureTarget)
	}
}
