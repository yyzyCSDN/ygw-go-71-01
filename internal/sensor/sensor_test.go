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
