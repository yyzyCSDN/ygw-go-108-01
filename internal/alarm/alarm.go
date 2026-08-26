package alarm

import (
	"sort"
	"sync"
	"time"
)

type Alarm struct {
	EngineID string
	Level    Level
	Kind     string
	Message  string
	At       time.Time
}

type Manager struct {
	mu     sync.Mutex
	active map[string]Alarm
	order  []string
	disp   *Dispatcher
}

func NewManager() *Manager {
	return &Manager{
		active: make(map[string]Alarm),
	}
}

func (m *Manager) SetDispatcher(dispatcher *Dispatcher) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.disp = dispatcher
}

func (m *Manager) Evaluate(id string, snap Snapshot) []Alarm {
	alarms := make([]Alarm, 0, 3)
	now := time.Now().UTC()
	if snap.Pressure < LowPressureLimit {
		alarms = append(alarms, Alarm{
			EngineID: id,
			Level:    LevelFatal,
			Kind:     KindOilPressureLow,
			Message:  "滑油压力低于保护限值",
			At:       now,
		})
	}
	if snap.OilTemp > HighOilTempLimit {
		alarms = append(alarms, Alarm{
			EngineID: id,
			Level:    LevelWarning,
			Kind:     KindOilTempHigh,
			Message:  "滑油温度超过报警限值",
			At:       now,
		})
	}
	if snap.Coolant > HighCoolantTempLimit {
		alarms = append(alarms, Alarm{
			EngineID: id,
			Level:    LevelWarning,
			Kind:     KindCoolantHigh,
			Message:  "冷却水温度超过报警限值",
			At:       now,
		})
	}
	return alarms
}

func (m *Manager) Raise(id string, level Level, kind string, message string) {
	if !level.Valid() {
		level = LevelWarning
	}
	m.mu.Lock()
	key := id + "|" + kind
	alarm := Alarm{
		EngineID: id,
		Level:    level,
		Kind:     kind,
		Message:  message,
		At:       time.Now().UTC(),
	}
	_, exists := m.active[key]
	if !exists {
		m.order = append(m.order, key)
	}
	m.active[key] = alarm
	m.mu.Unlock()
}

func (m *Manager) Clear(id string, kind string) {
	m.mu.Lock()
	key := id + "|" + kind
	if _, ok := m.active[key]; !ok {
		m.mu.Unlock()
		return
	}
	delete(m.active, key)
	for index, item := range m.order {
		if item == key {
			m.order = append(m.order[:index], m.order[index+1:]...)
			break
		}
	}
	m.mu.Unlock()
}

func (m *Manager) ClearEngine(id string) {
	m.mu.Lock()
	keys := make([]string, 0)
	for key := range m.active {
		if key[:len(id)] == id {
			keys = append(keys, key)
		}
	}
	m.mu.Unlock()
	for _, key := range keys {
		parts := splitKey(key)
		m.Clear(parts[0], parts[1])
	}
}

func (m *Manager) ClearAll() {
	m.mu.Lock()
	m.active = make(map[string]Alarm)
	m.order = nil
	m.mu.Unlock()
}

func splitKey(key string) []string {
	at := -1
	for index := 0; index < len(key); index++ {
		if key[index] == '|' {
			at = index
			break
		}
	}
	if at < 0 {
		return []string{key, ""}
	}
	return []string{key[:at], key[at+1:]}
}

func (m *Manager) Active() []Alarm {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Alarm, 0, len(m.active))
	for _, key := range m.order {
		if alarm, ok := m.active[key]; ok {
			out = append(out, alarm)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		left := out[i].Level.Rank()
		right := out[j].Level.Rank()
		if left != right {
			return left > right
		}
		return out[i].At.Before(out[j].At)
	})
	return out
}

func (m *Manager) Count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.active)
}

func (m *Manager) Flush() int {
	m.mu.Lock()
	dispatcher := m.disp
	alarms := make([]Alarm, 0, len(m.active))
	for _, key := range m.order {
		if alarm, ok := m.active[key]; ok {
			alarms = append(alarms, alarm)
		}
	}
	m.mu.Unlock()
	if dispatcher == nil || len(alarms) == 0 {
		return 0
	}
	for _, alarm := range alarms {
		dispatcher.Dispatch(alarm)
	}
	return len(alarms)
}
