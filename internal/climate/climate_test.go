package climate

import (
	"errors"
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

// TestApplyPermanentFailureSurfaced guards the regression where a device that
// fails to start was recorded as if it had started (zone "marked normal" while
// the greenhouse stayed unventilated). The fan is configured to fail
// permanently: Apply must return a wrapped ErrDeviceFailed, the zone must be
// flagged Degraded, and the persisted state must NOT report the fan as running.
func TestApplyPermanentFailureSurfaced(t *testing.T) {
	driver := NewSimDriver()
	source := &fakeSource{
		reading: &model.Reading{TempC: 32, HumidityPct: 80, CO2Ppm: 700, TakenAt: time.Now().UTC(), CalibVersion: 1},
	}
	controller := NewController(driver, source)
	controller.SetDeviceRetries(2)
	_ = controller.BindZone(model.NewZone("zone-a", "东区", 1200))

	driver.SetFailing("fan", true)
	err := controller.Apply("zone-a", model.Devices{Fan: true, Pad: true, Skylight: true})
	if err == nil {
		t.Fatal("apply returned nil for a failed device; failure was swallowed")
	}
	if !errors.Is(err, model.ErrDeviceFailed) {
		t.Fatalf("apply error must wrap ErrDeviceFailed, got: %v", err)
	}

	current, ok := controller.State("zone-a")
	if !ok {
		t.Fatal("zone state missing after failed apply")
	}
	if !current.Degraded {
		t.Fatal("zone must be marked degraded when a device failed to start")
	}
	if current.Devices.Fan {
		t.Fatal("fan must not be reported as running when it failed to start")
	}
	// The driver itself must also reflect the truth: the fan never started.
	if got := driver.State("zone-a").Fan; got {
		t.Fatal("driver fan must not be on after StartFan failed")
	}
	// Retries must actually have been attempted, not just a single throw.
	// retries=2 means the fan command is attempted 1 + 2 = 3 times.
	if got, want := driver.Calls("fan"), 3; got != want {
		t.Fatalf("fan called %d times, want %d (initial + 2 retries)", got, want)
	}
}

// TestApplyTransientFailureRetried verifies that a transient device fault is
// retried to success: the device ultimately starts, the zone is NOT marked
// degraded, and Apply reports no error.
func TestApplyTransientFailureRetried(t *testing.T) {
	driver := NewSimDriver()
	source := &fakeSource{
		reading: &model.Reading{TempC: 32, HumidityPct: 80, CO2Ppm: 700, TakenAt: time.Now().UTC(), CalibVersion: 1},
	}
	controller := NewController(driver, source)
	controller.SetDeviceRetries(2)
	_ = controller.BindZone(model.NewZone("zone-a", "东区", 1200))

	// The fan fails twice then recovers — within the retry budget.
	driver.SetTransient("fan", 2)
	err := controller.Apply("zone-a", model.Devices{Fan: true, Pad: true, Skylight: true})
	if err != nil {
		t.Fatalf("apply must succeed after transient retries, got: %v", err)
	}
	current, ok := controller.State("zone-a")
	if !ok {
		t.Fatal("zone state missing")
	}
	if current.Degraded {
		t.Fatal("zone must not be degraded after a recovered transient fault")
	}
	if !current.Devices.Fan {
		t.Fatal("fan must be running after transient retries succeeded")
	}
	if got := driver.State("zone-a").Fan; !got {
		t.Fatal("driver fan must be on after successful retry")
	}
	// initial attempt + 2 transient failures + 1 success = 3 calls
	if got, want := driver.Calls("fan"), 3; got != want {
		t.Fatalf("fan called %d times, want %d", got, want)
	}
}

// TestApplyPartialFailureIsolatesDevices ensures a failed device does not abort
// the rest: when the fan cannot start, the skylight and pad must still be
// applied, so the greenhouse vents whatever it can.
func TestApplyPartialFailureIsolatesDevices(t *testing.T) {
	driver := NewSimDriver()
	source := &fakeSource{
		reading: &model.Reading{TempC: 32, HumidityPct: 80, CO2Ppm: 700, TakenAt: time.Now().UTC(), CalibVersion: 1},
	}
	controller := NewController(driver, source)
	controller.SetDeviceRetries(1)
	_ = controller.BindZone(model.NewZone("zone-a", "东区", 1200))

	driver.SetFailing("fan", true)
	err := controller.Apply("zone-a", model.Devices{Fan: true, Pad: true, Skylight: true})
	if err == nil {
		t.Fatal("apply must surface the fan failure")
	}

	// Pad and skylight were independent of the fan failure and must still apply.
	if got := driver.State("zone-a"); !got.Pad || !got.Skylight {
		t.Fatalf("pad/skylight must still apply on fan failure, got %+v", got)
	}
}
