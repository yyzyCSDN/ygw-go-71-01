package sensor

import (
	"testing"
	"time"

	"greenhouse/internal/model"
)

func TestSensorReadCalibrated(t *testing.T) {
	sens := NewSensor(0)
	sens.Bind("zone-a", "sensor-a")
	if _, err := sens.Calibrate("sensor-a", 2, 1); err != nil {
		t.Fatalf("calibrate: %v", err)
	}
	sens.Register(model.Reading{
		SensorID:     "sensor-a",
		ZoneID:       "zone-a",
		TempC:        10,
		HumidityPct:  50,
		CO2Ppm:       700,
		SoilMoisture: 40,
		EvapRate:     0.3,
		TakenAt:      time.Now().UTC(),
	})
	reading, err := sens.Read("zone-a")
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if reading.TempC != 21 {
		t.Fatalf("temp = %v, want 21", reading.TempC)
	}
	if reading.HumidityPct != 101 {
		t.Fatalf("humidity = %v, want 101", reading.HumidityPct)
	}
	if reading.ZoneID != "zone-a" || reading.CalibVersion == 0 {
		t.Fatalf("reading metadata missing: %+v", reading)
	}
}

type captureSubscriber struct {
	got []model.Calibration
}

func (c *captureSubscriber) OnCalibration(entry model.Calibration) error {
	c.got = append(c.got, entry)
	return nil
}

func TestCalibrateNotifiesSubscriber(t *testing.T) {
	sens := NewSensor(0)
	sub := &captureSubscriber{}
	sens.Subscribe(sub)
	entry, err := sens.Calibrate("sensor-a", 1.5, 2.0)
	if err != nil {
		t.Fatalf("calibrate: %v", err)
	}
	if len(sub.got) != 1 {
		t.Fatalf("subscriber notified %d times, want 1", len(sub.got))
	}
	if sub.got[0].Version != entry.Version {
		t.Fatalf("notified version = %d, want %d", sub.got[0].Version, entry.Version)
	}
	history := sens.CalibrationHistory("sensor-a", 10)
	if len(history) != 1 || history[0].Version != entry.Version {
		t.Fatalf("history = %+v, want entry %d", history, entry.Version)
	}
}
