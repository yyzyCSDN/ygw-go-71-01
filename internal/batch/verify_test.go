package batch

import (
	"testing"
	"time"

	"greenhouse/internal/model"
)

func TestBatchSchedKeepsLatestVersion(t *testing.T) {
	manager := NewManager(nil, nil)
	now := time.Now().UTC()
	manager.sched["zone-a"] = model.ScheduleEntry{ZoneID: "zone-a", Crop: "tomato", IntervalHours: 8, NextRun: now, Version: 1, Enabled: true}
	manager.sched["zone-b"] = model.ScheduleEntry{ZoneID: "zone-b", Crop: "cucumber", IntervalHours: 8, NextRun: now, Version: 2, Enabled: true}
	stale := []model.ScheduleEntry{{ZoneID: "zone-a", Crop: "tomato", IntervalHours: 8, NextRun: now, Version: 1, Enabled: true}}
	if _, err := manager.Writeback(stale); err != nil {
		t.Fatalf("writeback: %v", err)
	}
	if _, ok := manager.SchedEntry("zone-b"); !ok {
		t.Fatal("boundary batch schedule lost after writeback")
	}
	entryA, ok := manager.SchedEntry("zone-a")
	if !ok || entryA.Crop != "tomato" {
		t.Fatalf("zone-a schedule wrong: %+v", entryA)
	}
}
