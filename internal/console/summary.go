package console

func (c *Console) Summary() map[string]any {
	data := c.mon.Summary()
	engines := make([]map[string]any, 0, len(data.Engines))
	for _, view := range data.Engines {
		engines = append(engines, map[string]any{
			"id":            view.ID,
			"state":         string(view.State),
			"speed":         view.Speed,
			"mode":          string(view.Mode),
			"trip":          view.Trip,
			"protection":    view.Protection,
			"oil_pressure":  view.Pressure,
			"oil_temp":      view.OilTemp,
			"coolant_temp":  view.Coolant,
		})
	}
	alarms := make([]map[string]any, 0, len(data.Alarms))
	for _, item := range data.Alarms {
		alarms = append(alarms, map[string]any{
			"level":   string(item.Level),
			"kind":    item.Kind,
			"message": item.Message,
			"at":      item.At.Format("15:04:05"),
		})
	}
	aux := make([]map[string]any, 0, len(data.Aux))
	for _, machine := range data.Aux {
		aux = append(aux, map[string]any{
			"id":    machine.ID,
			"load":  machine.Load,
			"state": string(machine.State),
		})
	}
	records := make([]map[string]any, 0, len(data.Records))
	for _, entry := range data.Records {
		records = append(records, map[string]any{
			"at":       entry.At.Format("2006-01-02T15:04:05.000Z"),
			"engine":   entry.EngineID,
			"kind":     entry.Kind,
			"message":  entry.Message,
			"hash":     entry.Hash,
		})
	}
	return map[string]any{
		"engines":     engines,
		"alarms":      alarms,
		"trip_alarms": len(data.TripAlarms),
		"alarm_count": data.AlarmCount,
		"aux":         aux,
		"records":     records,
		"record_stat": map[string]any{
			"open":   data.RecordStat.Open,
			"closed": data.RecordStat.Closed,
			"total":  data.RecordStat.Total,
		},
		"governor_yields":   c.mon.GovernorYields(),
		"governor_faults":   c.mon.GovernorFaults(),
		"stale_events":      c.mon.StaleEventCount(),
		"applied_events":    c.mon.AppliedEvents(),
		"event_apply_faults": c.mon.EventApplyFaults(),
		"duplicate_rejects": c.mon.DuplicateRejects(),
		"record_flushes":    c.mon.RecordFlushes(),
	}
}
