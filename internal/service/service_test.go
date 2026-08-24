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
