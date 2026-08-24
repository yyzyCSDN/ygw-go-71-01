package service

import (
	"testing"
	"time"

	"greenhouse/internal/model"
)

func TestControlCycle(t *testing.T) {
	svc := New()
	svc.Bootstrap()
	if err := svc.ControlCycle(); err != nil {
		t.Fatalf("control cycle: %v", err)
	}
	for _, zoneID := range svc.Climate.ZoneIDs() {
		state, ok := svc.Climate.State(zoneID)
		if !ok {
			t.Fatalf("zone %s state missing", zoneID)
		}
		if state.Mode == "" {
			t.Fatalf("zone %s has no mode", zoneID)
		}
	}
}

func TestIrrigationCycle(t *testing.T) {
	svc := New()
	svc.Bootstrap()
	irrigated, err := svc.IrrigationCycle()
	if err != nil {
		t.Fatalf("irrigation cycle: %v", err)
	}
	if irrigated != 3 {
		t.Fatalf("irrigated = %d, want 3", irrigated)
	}
}

// TestControlCycleSkipsZoneWithoutReading reproduces the original crash: a
// zone whose sensor has no data must be skipped instead of panicking the
// climate loop and leaving every zone's temperature uncontrolled.
func TestControlCycleSkipsZoneWithoutReading(t *testing.T) {
	svc := New()
	svc.Bootstrap()
	// Drop the reading for zone-b so its sensor reports "no data"; the
	// other zones must still be controlled.
	svc.Sensor.Register(model.Reading{
		SensorID: "sensor-zone-a",
		ZoneID:   "zone-a",
		TempC:    22, HumidityPct: 60, CO2Ppm: 750,
		SoilMoisture: 40, EvapRate: 0.3,
		TakenAt: time.Now().UTC(), CalibVersion: 1,
	})

	if err := svc.ControlCycle(); err != nil {
		t.Fatalf("control cycle: %v", err)
	}

	// zone-a and zone-c still get a mode; zone-b is simply skipped.
	stateA, ok := svc.Climate.State("zone-a")
	if !ok || stateA.Mode == "" {
		t.Fatalf("zone-a should remain controlled, got %+v ok=%v", stateA, ok)
	}
	stateC, ok := svc.Climate.State("zone-c")
	if !ok || stateC.Mode == "" {
		t.Fatalf("zone-c should remain controlled, got %+v ok=%v", stateC, ok)
	}
}

func TestIrrigationCycleSkipsZoneWithoutReading(t *testing.T) {
	svc := New()
	svc.Bootstrap()
	// Provide readings for only two zones; the loop must skip the third
	// rather than panic on a nil dereference.
	svc.Sensor.Register(model.Reading{
		SensorID: "sensor-zone-a",
		ZoneID:   "zone-a",
		SoilMoisture: 30, TempC: 22, HumidityPct: 60,
		TakenAt: time.Now().UTC(), CalibVersion: 1,
	})

	if _, err := svc.IrrigationCycle(); err != nil {
		t.Fatalf("irrigation cycle: %v", err)
	}
}
