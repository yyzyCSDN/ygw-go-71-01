package service

import "time"

func (s *Service) Status() map[string]any {
	zones := make([]map[string]any, 0)
	completions := make(map[string]any)
	doneRecords := 0
	for _, record := range s.Irrig.Records() {
		if record.Done() {
			doneRecords++
		}
	}
	for _, zoneID := range s.Climate.ZoneIDs() {
		state, _ := s.Climate.State(zoneID)
		valveState, _ := s.Valves.State(zoneID)
		if completion, ok := s.Irrig.Completion(zoneID); ok {
			completions[zoneID] = completion
		}
		zoneRow := map[string]any{
			"id":             zoneID,
			"season":         string(s.Climate.Season()),
			"mode":           state.Mode,
			"devices":        state.Devices,
			"active_devices": state.Devices.ActiveCount(),
			"valve_open":     valveState.Open,
			"degraded":       state.Degraded,
			"recent_records": s.Irrig.RecentRecords(zoneID, 5),
			"rotations":      s.Batch.RecentRotations(zoneID, 5),
		}
		if route, ok := s.Irrig.Route(zoneID); ok {
			zoneRow["route_crop"] = route.Crop
		}
		if entry, ok := s.Batch.SchedEntry(zoneID); ok {
			zoneRow["sched_entry"] = entry
		}
		if plan, ok := s.Batch.CurrentPlan(zoneID); ok {
			zoneRow["current_plan"] = plan
		}
		if command, ok := s.Valves.LastDone(zoneID); ok && command.Done() {
			zoneRow["last_done"] = command
		}
		zones = append(zones, zoneRow)
	}
	return map[string]any{
		"season":         string(s.Climate.Season()),
		"zones":          zones,
		"routes":         s.Irrig.Routes(),
		"route_count":    s.Irrig.RouteCount(),
		"records":        s.Irrig.Records(),
		"done_records":   doneRecords,
		"plans":          s.Batch.AllPlans(),
		"plan_count":     s.Batch.PlanCount(),
		"sched_count":    s.Batch.SchedCount(),
		"completions":    completions,
		"done_commands":  s.Valves.DoneHistory("", 20),
		"calibrations":   s.Sensor.CalibrationHistory("", 10),
		"calib_count":    s.Sensor.CalibrationCount(),
		"reading_count":  s.Sensor.ReadingCount(),
		"dedup_size":     s.Dedup.Size(),
		"states":         s.Climate.AllStates(),
		"state_count":    s.Climate.StateCount(),
		"journal_cached": s.Irrig.JournalCached(),
		"alerts_count":   s.Notifier.Count(),
		"open_valves":    s.Valves.OpenCount(),
		"alerts":         s.Notifier.Recent("", time.Time{}, 20),
	}
}
