package alarm

func ShouldTrip(snap Snapshot) bool {
	return snap.Pressure < LowPressureLimit
}

func TripAlarms(alarms []Alarm) []Alarm {
	out := make([]Alarm, 0, len(alarms))
	for _, item := range alarms {
		if item.Kind == KindTripActive {
			out = append(out, item)
		}
	}
	return out
}
