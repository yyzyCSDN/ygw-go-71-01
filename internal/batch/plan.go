package batch

import (
	"sort"
	"time"

	"greenhouse/internal/model"
)

func clonePlans(source map[string]model.CropPlan) []model.CropPlan {
	plans := make([]model.CropPlan, 0, len(source))
	for _, plan := range source {
		plans = append(plans, plan)
	}
	sort.Slice(plans, func(i, j int) bool { return plans[i].ZoneID < plans[j].ZoneID })
	return plans
}

func cloneSched(source map[string]model.ScheduleEntry) []model.ScheduleEntry {
	entries := make([]model.ScheduleEntry, 0, len(source))
	for _, entry := range source {
		entries = append(entries, entry)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].ZoneID < entries[j].ZoneID })
	return entries
}

func cloneIrrigated(source map[string]time.Time) map[string]time.Time {
	copied := make(map[string]time.Time, len(source))
	for zoneID, at := range source {
		copied[zoneID] = at
	}
	return copied
}
