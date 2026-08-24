package irrig

import (
	"testing"
	"time"

	"greenhouse/internal/model"
)

// recordingBatch captures every writeback so SyncSchedToBatch can be asserted
// against the batch's schedule table.
type recordingBatch struct {
	received []model.ScheduleEntry
}

func (r *recordingBatch) Snapshot() (model.Snapshot, error) {
	return model.Snapshot{Routes: r.received}, nil
}

func (r *recordingBatch) Writeback(entries []model.ScheduleEntry) (int, error) {
	r.received = append(r.received, entries...)
	return len(entries), nil
}

// TestSyncSchedToBatchForwardsAllRoutes reproduces the boundary-zone
// regression: after advancing a zone past its NextRun, SyncSchedToBatch used
// to forward only Expired entries, dropping the boundary zone. Every route
// must be forwarded so boundary zones stay in the schedule table and keep
// participating in scheduling.
func TestSyncSchedToBatchForwardsAllRoutes(t *testing.T) {
	batch := &recordingBatch{}
	scheduler := NewScheduler(nil, batch)
	scheduler.BindZoneArea("zone-a", 1200)
	scheduler.BindZoneArea("zone-b", 1500)
	for _, zone := range []string{"zone-a", "zone-b"} {
		plan := model.CropPlan{
			ZoneID:         zone,
			Crop:           "tomato",
			MoistureTarget: 55,
			EvapFactor:     1.0,
			VolumePerM2:    3.5,
			IntervalHours:  8,
			Version:        1,
		}
		if _, err := scheduler.RebuildRoutes(plan); err != nil {
			t.Fatalf("rebuild %s: %v", zone, err)
		}
	}
	// Advance zone-a past NextRun so it is no longer Expired (a boundary zone
	// that just got irrigated).
	scheduler.advanceRoute("zone-a", 8)

	now := time.Now().UTC()
	zoneA, _ := scheduler.Route("zone-a")
	if zoneA.Expired(now) {
		t.Fatalf("zone-a should have advanced past NextRun")
	}

	merged, err := scheduler.SyncSchedToBatch()
	if err != nil {
		t.Fatalf("sync: %v", err)
	}
	if merged != 2 {
		t.Fatalf("merged = %d, want 2 (boundary zone dropped)", merged)
	}
	if len(batch.received) != 2 {
		t.Fatalf("forwarded = %d entries, want 2", len(batch.received))
	}
	seen := map[string]bool{}
	for _, entry := range batch.received {
		seen[entry.ZoneID] = true
	}
	if !seen["zone-a"] || !seen["zone-b"] {
		t.Fatalf("boundary zone missing from writeback: %v", seen)
	}
}
