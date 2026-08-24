package sensor

import (
	"errors"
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

// TestSensorReadNoDataDoesNotReturnNilNil guards against the original crash:
// a sensor with no data must surface an explicit error instead of the
// ambiguous (nil, nil) that left callers dereferencing a nil pointer.
func TestSensorReadNoDataDoesNotReturnNilNil(t *testing.T) {
	t.Run("unbound zone", func(t *testing.T) {
		sens := NewSensor(0)
		_, err := sens.Read("zone-a")
		if !errors.Is(err, model.ErrNoReading) {
			t.Fatalf("err = %v, want ErrNoReading", err)
		}
	})

	t.Run("bound sensor with no reading", func(t *testing.T) {
		sens := NewSensor(0)
		sens.Bind("zone-a", "sensor-a")
		_, err := sens.Read("zone-a")
		if !errors.Is(err, model.ErrNoReading) {
			t.Fatalf("err = %v, want ErrNoReading", err)
		}
	})

	t.Run("stale reading", func(t *testing.T) {
		sens := NewSensor(time.Millisecond)
		sens.Bind("zone-a", "sensor-a")
		sens.Register(model.Reading{
			SensorID: "sensor-a",
			ZoneID:   "zone-a",
			TakenAt:  time.Now().UTC().Add(-time.Minute),
		})
		_, err := sens.Read("zone-a")
		if !errors.Is(err, model.ErrStaleReading) {
			t.Fatalf("err = %v, want ErrStaleReading", err)
		}
	})

	t.Run("uncalibrated sensor", func(t *testing.T) {
		sens := NewSensor(0)
		sens.Bind("zone-a", "sensor-a")
		sens.Register(model.Reading{
			SensorID: "sensor-a",
			ZoneID:   "zone-a",
			TempC:    20, HumidityPct: 50,
			TakenAt: time.Now().UTC(),
		})
		_, err := sens.Read("zone-a")
		if !errors.Is(err, model.ErrUnknownSensor) {
			t.Fatalf("err = %v, want ErrUnknownSensor", err)
		}
	})
}
