package sensor

import (
	"testing"

	"greenhouse/internal/climate"
)

func TestCalibSyncedToClimate(t *testing.T) {
	driver := climate.NewSimDriver()
	sens := NewSensor(0)
	controller := climate.NewController(driver, sens)
	sens.Subscribe(controller)
	entry, err := sens.Calibrate("sensor-a", 2, 1)
	if err != nil {
		t.Fatalf("calibrate: %v", err)
	}
	got, ok := controller.Calibration("sensor-a")
	if !ok {
		t.Fatal("climate did not receive calibration")
	}
	if got.Version != entry.Version || got.Slope != 2 || got.Offset != 1 {
		t.Fatalf("climate calibration mismatch: %+v", got)
	}
}
