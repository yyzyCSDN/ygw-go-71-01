package model

import "time"

type ScheduleEntry struct {
	ZoneID        string
	Crop          string
	WaterTargetL  float64
	MoistureTarget float64
	IntervalHours int
	NextRun       time.Time
	Version       uint64
	Enabled       bool
}

func (e ScheduleEntry) Expired(now time.Time) bool {
	return e.Enabled && !e.NextRun.After(now)
}

type IrrigationRecord struct {
	ID         string
	ZoneID     string
	StartedAt  time.Time
	FinishedAt time.Time
	VolumeL    float64
	Status     string
}

func (r IrrigationRecord) Done() bool {
	return r.Status == "done"
}
