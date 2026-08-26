package irrig

import (
	"testing"
	"time"

	"greenhouse/internal/model"
	"greenhouse/internal/valve"
)

func TestIrrigDoneWritebackErrorNotSwallowed(t *testing.T) {
	valves := valve.NewController()
	valves.SetFailWriteback(true)
	scheduler := NewScheduler(valves, nil)
	record := model.IrrigationRecord{
		ID:         "irr-1",
		ZoneID:     "zone-a",
		StartedAt:  time.Now().UTC(),
		FinishedAt: time.Now().UTC().Add(time.Second),
		VolumeL:    100,
	}
	if err := scheduler.Complete("zone-a", record); err == nil {
		t.Fatal("irrigation done writeback failure was swallowed")
	}
}
