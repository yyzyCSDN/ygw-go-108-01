package lube

import (
	"shipengine/internal/engine"
	"shipengine/internal/safety"
)

func (m *Monitor) rebuildProtections(statuses []engine.Status) {
	states := make(map[string]safety.State, len(statuses))
	for _, status := range statuses {
		if status.Trip {
			states[status.ID] = safety.StateTripped
			continue
		}
		states[status.ID] = safety.StateArmed
	}
	m.safety.Rebuild(states)
}

func (m *Monitor) syncTripMirror(statuses []engine.Status) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, status := range statuses {
		if !status.Trip {
			delete(m.trips, status.ID)
			continue
		}
		if _, ok := m.trips[status.ID]; !ok {
			m.trips[status.ID] = "recovered"
		}
	}
}
