package model

import "time"

type Snapshot struct {
	Version     uint64
	TakenAt     time.Time
	Routes      []ScheduleEntry
	IrrigatedAt map[string]time.Time
	Plans       []CropPlan
}

func (s Snapshot) IsEmpty() bool {
	return len(s.Plans) == 0 && len(s.Routes) == 0
}
