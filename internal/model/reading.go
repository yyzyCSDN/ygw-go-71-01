package model

import "time"

type Reading struct {
	SensorID     string
	ZoneID       string
	TempC        float64
	HumidityPct  float64
	CO2Ppm       float64
	SoilMoisture float64
	EvapRate     float64
	TakenAt      time.Time
	CalibVersion uint64
}

func (r Reading) IsStale(now time.Time, maxAge time.Duration) bool {
	return now.Sub(r.TakenAt) > maxAge
}

func (r Reading) BelowMoisture(target float64) bool {
	return r.SoilMoisture < target
}
