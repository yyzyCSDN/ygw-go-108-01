package lube

import (
	"sort"

	"shipengine/internal/alarm"
	"shipengine/internal/auxp"
	"shipengine/internal/engine"
	"shipengine/internal/record"
)

type EngineView struct {
	ID         string
	State      engine.State
	Speed      int
	Mode       engine.Mode
	Trip       bool
	Protection string
	Pressure   float64
	OilTemp    float64
	Coolant    float64
}

type SummaryData struct {
	Engines    []EngineView
	Alarms     []alarm.Alarm
	TripAlarms []alarm.Alarm
	Aux        []auxp.Machine
	Records    []record.Entry
	RecordStat struct {
		Open   int
		Closed int
		Total  int
	}
	AlarmCount int
}

func (m *Monitor) Summary() SummaryData {
	statuses := m.engine.SnapshotAll()
	active := m.alarm.Active()
	views := make([]EngineView, 0, len(statuses))
	for _, status := range statuses {
		sensor := m.sensorsFor(status.ID)
		views = append(views, EngineView{
			ID:         status.ID,
			State:      status.State,
			Speed:      status.Speed,
			Mode:       status.Mode,
			Trip:       status.Trip,
			Protection: string(m.safety.State(status.ID)),
			Pressure:   sensor.pressure,
			OilTemp:    sensor.oilTemp,
			Coolant:    sensor.coolant,
		})
	}
	return SummaryData{
		Engines:    views,
		Alarms:     active,
		TripAlarms: alarm.TripAlarms(active),
		Aux:        m.auxm.Snapshot(),
		Records:    m.rec.Tail(20),
		RecordStat: struct {
			Open   int
			Closed int
			Total  int
		}{
			Open:   m.rec.OpenCount(),
			Closed: m.rec.ClosedCount(),
			Total:  m.rec.EntryCount(),
		},
		AlarmCount: m.alarm.Count(),
	}
}

func (m *Monitor) engineIDs() []string {
	statuses := m.engine.SnapshotAll()
	ids := make([]string, 0, len(statuses))
	for _, status := range statuses {
		ids = append(ids, status.ID)
	}
	sort.Strings(ids)
	return ids
}

func (m *Monitor) GoTick() int {
	count := 0
	for _, id := range m.engineIDs() {
		// 机旁就地操纵期间，集控自动调速不得介入，避免与机旁车钟指令冲突；
		// 切回集控(mode=auto)后恢复自动调速。
		if !m.shouldGovern(id) {
			m.mu.Lock()
			m.governorYields++
			m.mu.Unlock()
			continue
		}
		pressure, _ := m.livePressure(id)
		if err := m.engine.AdjustSpeed(id, pressure); err != nil {
			m.mu.Lock()
			m.governorFaults++
			m.mu.Unlock()
			continue
		}
		count++
	}
	return count
}

func (m *Monitor) shouldGovern(id string) bool {
	mode, err := m.engine.Mode(id)
	if err != nil {
		return false
	}
	return mode == engine.ModeAuto
}

func (m *Monitor) GovernorYields() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.governorYields
}

func (m *Monitor) GovernorFaults() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.governorFaults
}

func (m *Monitor) StopProgressTick() int {
	count := 0
	for _, id := range m.engineIDs() {
		state, err := m.engine.State(id)
		if err != nil {
			continue
		}
		if state != engine.StateStopping {
			continue
		}
		speed, err := m.engine.Speed(id)
		if err != nil {
			continue
		}
		if speed > 0 {
			next := speed - 60
			if next < 0 {
				next = 0
			}
			_ = m.engine.RampSpeed(id, next)
			count++
		}
	}
	return count
}

func (m *Monitor) MonitorTick() int {
	overloads := m.auxm.MonitorCycle()
	m.evaluateAutoTrip()
	m.flushRecords()
	m.alarm.Flush()
	return overloads
}

func (m *Monitor) evaluateAutoTrip() {
	for _, id := range m.engineIDs() {
		snap := m.sensorsFor(id).live()
		if alarm.ShouldTrip(snap) {
			if _, tripped := m.TripReason(id); tripped {
				continue
			}
			_ = m.TripEngine(id, "oil_pressure_low")
			continue
		}
		m.alarm.ClearEngine(id)
		for _, item := range m.EvaluateAlarm(id) {
			m.alarm.Raise(id, item.Level, item.Kind, item.Message)
		}
	}
}

func (m *Monitor) flushRecords() {
	session, err := m.rec.OpenSession()
	if err != nil {
		return
	}
	m.mu.Lock()
	pending := m.pendingRecords
	m.pendingRecords = nil
	m.mu.Unlock()
	for _, entry := range pending {
		_ = session.Write(entry)
	}
	if err := session.Close(); err != nil {
		m.record("record_flush_error", err.Error())
		return
	}
	m.mu.Lock()
	m.recordFlushes++
	m.mu.Unlock()
}

func (m *Monitor) RecordFlushes() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.recordFlushes
}

func (m *Monitor) recordFor(id string, kind string, message string) {
	entry := record.Entry{
		At:       m.now().UTC(),
		EngineID: id,
		Kind:     kind,
		Message:  message,
	}
	m.mu.Lock()
	m.pendingRecords = append(m.pendingRecords, entry)
	m.mu.Unlock()
}

func (m *Monitor) record(kind string, message string) {
	m.recordFor("sys", kind, message)
}
