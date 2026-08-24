package batch

import (
	"sort"
	"sync"

	"greenhouse/internal/model"
)

type RotationLog struct {
	mu     sync.Mutex
	events []model.CropPlan
}

func NewRotationLog() *RotationLog {
	return &RotationLog{}
}

func (r *RotationLog) Record(plan model.CropPlan) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, plan)
}

func (r *RotationLog) Events() []model.CropPlan {
	r.mu.Lock()
	defer r.mu.Unlock()
	events := make([]model.CropPlan, len(r.events))
	copy(events, r.events)
	sort.Slice(events, func(i, j int) bool { return events[i].UpdatedAt.Before(events[j].UpdatedAt) })
	return events
}
