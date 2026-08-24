package sensor

import (
	"testing"

	"greenhouse/internal/model"
)

func TestCalibStoreLookup(t *testing.T) {
	store := NewCalibStore()
	version := store.NextVersion()
	if version != 2 {
		t.Fatalf("version = %d, want 2", version)
	}
	entry := model.Calibration{SensorID: "sensor-a", Slope: 1, Offset: 0, Version: version}
	if err := store.Add(entry); err != nil {
		t.Fatalf("add: %v", err)
	}
	got, err := store.Lookup("sensor-a")
	if err != nil {
		t.Fatalf("lookup: %v", err)
	}
	if got.Version != version {
		t.Fatalf("version = %d, want %d", got.Version, version)
	}
	if err := store.Add(entry); err == nil {
		t.Fatal("duplicate version accepted")
	}
	if _, err := store.Lookup("sensor-missing"); err == nil {
		t.Fatal("missing sensor lookup accepted")
	}
}
