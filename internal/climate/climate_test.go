package climate

import (
	"testing"
	"time"

	"greenhouse/internal/model"
)

type fakeSource struct {
	reading *model.Reading
	err     error
}

func (f *fakeSource) Read(zoneID string) (*model.Reading, error) {
	if f.err != nil {
		return nil, f.err
	}
	if f.reading == nil {
		return nil, model.ErrNoReading
	}
	copied := *f.reading
	copied.ZoneID = zoneID
	return &copied, nil
}

func TestEvaluateCoolingDecision(t *testing.T) {
	driver := NewSimDriver()
	source := &fakeSource{
		reading: &model.Reading{TempC: 32, HumidityPct: 80, CO2Ppm: 700, TakenAt: time.Now().UTC(), CalibVersion: 1},
	}
	controller := NewController(driver, source)
	if err := controller.BindZone(model.NewZone("zone-a", "东区", 1200)); err != nil {
		t.Fatalf("bind: %v", err)
	}
	devices, err := controller.Evaluate("zone-a")
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	if !devices.Fan || !devices.Pad {
		t.Fatalf("expected cooling devices, got %+v", devices)
	}
	if !devices.Skylight {
		t.Fatal("expected skylight open during summer cooling")
	}
}

func TestEvaluateWinterHeating(t *testing.T) {
	driver := NewSimDriver()
	source := &fakeSource{
		reading: &model.Reading{TempC: 8, HumidityPct: 50, CO2Ppm: 800, TakenAt: time.Now().UTC(), CalibVersion: 1},
	}
	controller := NewController(driver, source)
	_ = controller.BindZone(model.NewZone("zone-a", "东区", 1200))
	if err := controller.SetSeason(model.SeasonWinter); err != nil {
		t.Fatalf("set season: %v", err)
	}
	devices, err := controller.Evaluate("zone-a")
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	if !devices.Heater {
		t.Fatalf("expected heater, got %+v", devices)
	}
	if devices.Skylight {
		t.Fatal("skylight must stay closed in winter")
	}
}

func TestApplyHappyPath(t *testing.T) {
	driver := NewSimDriver()
	source := &fakeSource{
		reading: &model.Reading{TempC: 25, HumidityPct: 60, CO2Ppm: 750, TakenAt: time.Now().UTC(), CalibVersion: 1},
	}
	controller := NewController(driver, source)
	_ = controller.BindZone(model.NewZone("zone-a", "东区", 1200))
	if err := controller.Apply("zone-a", model.Devices{Fan: true, Pad: true, Skylight: true}); err != nil {
		t.Fatalf("apply: %v", err)
	}
	state := driver.State("zone-a")
	if !state.Fan || !state.Pad || !state.Skylight {
		t.Fatalf("driver state not applied: %+v", state)
	}
	current, ok := controller.State("zone-a")
	if !ok {
		t.Fatal("zone state missing")
	}
	if current.Mode != "cooling" {
		t.Fatalf("mode = %s, want cooling", current.Mode)
	}
}

func TestOnCalibrationSyncsCoefficients(t *testing.T) {
	driver := NewSimDriver()
	source := &fakeSource{
		reading: &model.Reading{TempC: 25, HumidityPct: 60, CO2Ppm: 750, TakenAt: time.Now().UTC(), CalibVersion: 1},
	}
	controller := NewController(driver, source)
	_ = controller.BindZone(model.NewZone("zone-a", "东区", 1200))
	entry := model.Calibration{SensorID: "sensor-a", Slope: 1.5, Offset: 2.0, Version: 7}
	if err := controller.OnCalibration(entry); err != nil {
		t.Fatalf("on calibration: %v", err)
	}
	got, ok := controller.Calibration("sensor-a")
	if !ok {
		t.Fatal("calibration not synced to controller")
	}
	if got.Version != 7 || got.Slope != 1.5 || got.Offset != 2.0 {
		t.Fatalf("synced calibration = %+v, want %+v", got, entry)
	}
}
