package climate

import (
	"testing"
	"time"

	"greenhouse/internal/model"
)

type oracleClimateSource struct {
	reading *model.Reading
}

func (s *oracleClimateSource) Read(zoneID string) (*model.Reading, error) {
	if s.reading == nil {
		return nil, model.ErrNoReading
	}
	reading := *s.reading
	reading.ZoneID = zoneID
	return &reading, nil
}

func TestClimateErrorNotSwallowed(t *testing.T) {
	driver := NewSimDriver()
	driver.SetFailing("fan", true)
	source := &oracleClimateSource{
		reading: &model.Reading{TempC: 25, HumidityPct: 60, CO2Ppm: 750, TakenAt: time.Now().UTC(), CalibVersion: 1},
	}
	controller := NewController(driver, source)
	_ = controller.BindZone(model.NewZone("zone-a", "东区", 1200))
	if err := controller.Apply("zone-a", model.Devices{Fan: true}); err == nil {
		t.Fatal("device failure was swallowed")
	}
}
