package service

import "testing"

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

// TestCalibrateSyncsToClimate reproduces the reported bug: after calibration
// results are written back, the climate controller must see the new coefficients
// instead of continuing to evaluate against the stale ones.
func TestCalibrateSyncsToClimate(t *testing.T) {
	svc := New()
	svc.Bootstrap()
	const sensorID = "sensor-zone-a"
	entry, err := svc.Sensor.Calibrate(sensorID, 1.5, 2.0)
	if err != nil {
		t.Fatalf("calibrate: %v", err)
	}
	synced, ok := svc.Climate.Calibration(sensorID)
	if !ok {
		t.Fatal("calibration result not synced to climate controller")
	}
	if synced.Version != entry.Version {
		t.Fatalf("climate calib version = %d, want %d", synced.Version, entry.Version)
	}
	if synced.Slope != 1.5 || synced.Offset != 2.0 {
		t.Fatalf("climate calib = %+v, want slope 1.5 offset 2.0", synced)
	}
}
