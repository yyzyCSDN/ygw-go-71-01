package climate

import (
	"testing"
	"time"

	"greenhouse/internal/batch"
	"greenhouse/internal/model"
)

type oracleSeasonSource struct {
	reading *model.Reading
}

func (s *oracleSeasonSource) Read(zoneID string) (*model.Reading, error) {
	if s.reading == nil {
		return nil, model.ErrNoReading
	}
	reading := *s.reading
	reading.ZoneID = zoneID
	return &reading, nil
}

func TestClimateStateUsesLatestSeason(t *testing.T) {
	driver := NewSimDriver()
	source := &oracleSeasonSource{
		reading: &model.Reading{TempC: 8, HumidityPct: 50, CO2Ppm: 800, TakenAt: time.Now().UTC(), CalibVersion: 1},
	}
	controller := NewController(driver, source)
	_ = controller.BindZone(model.NewZone("zone-a", "东区", 1200))
	manager := batch.NewManager(nil, controller)
	if err := manager.SetSeason(model.SeasonWinter); err != nil {
		t.Fatalf("set season: %v", err)
	}
	if controller.Season() != model.SeasonWinter {
		t.Fatalf("climate season = %s, want winter", controller.Season())
	}
}
