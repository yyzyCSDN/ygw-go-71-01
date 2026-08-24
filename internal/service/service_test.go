package service

import (
	"errors"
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

// TestControlCycleSurfacesDeviceFailure guards the regression where a failed
// device start was swallowed as success. With the fan permanently failing in
// one zone, ControlCycle must return a non-nil error wrapping
// model.ErrDeviceFailed, mark that zone Degraded, and still drive the other
// zones (no early abort).
func TestControlCycleSurfacesDeviceFailure(t *testing.T) {
	svc := New()
	svc.Bootstrap()
	// Drive a warm, humid reading so the control cycle actually wants to start
	// the fan for ventilation/cooling.
	for _, zoneID := range svc.Climate.ZoneIDs() {
		sensorID := "sensor-" + zoneID
		svc.Sensor.Register(model.Reading{
			SensorID:     sensorID,
			ZoneID:       zoneID,
			TempC:        33,
			HumidityPct:  88,
			CO2Ppm:       700,
			SoilMoisture: 40,
			EvapRate:     0.4,
			TakenAt:      time.Now().UTC(),
			CalibVersion: 1,
		})
	}
	// zone-a's fan fails permanently; zone-b/c must still be controlled.
	svc.SetDeviceFailing("fan", true)

	err := svc.ControlCycle()
	if err == nil {
		t.Fatal("control cycle returned nil for a failed device; failure was swallowed")
	}
	if !errors.Is(err, model.ErrDeviceFailed) {
		t.Fatalf("control cycle error must wrap ErrDeviceFailed, got: %v", err)
	}

	a, ok := svc.Climate.State("zone-a")
	if !ok {
		t.Fatal("zone-a state missing")
	}
	if !a.Degraded {
		t.Fatal("zone-a must be marked degraded after fan start failed")
	}
	if a.Devices.Fan {
		t.Fatal("zone-a fan must not be reported as running when it failed to start")
	}
	// An explicit device-failed alert must have been emitted.
	alerts := svc.Notifier.Recent("zone-a", time.Now().UTC().Add(-1*time.Hour), 50)
	if len(alerts) == 0 {
		t.Fatal("expected a device_failed alert for zone-a")
	}

	// The control cycle must NOT have aborted at the first failing zone: every
	// zone still received a control pass (state present and non-empty mode).
	for _, zoneID := range svc.Climate.ZoneIDs() {
		st, ok := svc.Climate.State(zoneID)
		if !ok {
			t.Fatalf("zone %s state missing — cycle aborted early", zoneID)
		}
		if st.Mode == "" {
			t.Fatalf("zone %s has no mode — not visited", zoneID)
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
