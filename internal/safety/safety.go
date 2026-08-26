package safety

import (
	"errors"
	"sync"
	"time"

	"shipengine/internal/event"
)

type State string

const (
	StateArmed   State = "armed"
	StateTripped State = "tripped"
	StateReset   State = "reset"
)

var (
	ErrAlreadyTripped = errors.New("protection already tripped")
	ErrNotTripped     = errors.New("protection not tripped")
	ErrNotRegistered  = errors.New("engine protection not registered")
)

type TripInfo struct {
	EngineID string
	Reason   string
	At       time.Time
}

type protection struct {
	state State
	trip  TripInfo
}

type Manager struct {
	mu       sync.Mutex
	bus      *event.Bus
	protects map[string]*protection
}

func NewManager(bus *event.Bus) *Manager {
	return &Manager{
		bus:      bus,
		protects: make(map[string]*protection),
	}
}

func (m *Manager) Register(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.protects[id] = &protection{state: StateArmed}
}

func (m *Manager) Trip(id string, reason string) error {
	m.mu.Lock()
	protect, ok := m.protects[id]
	if !ok {
		m.mu.Unlock()
		return ErrNotRegistered
	}
	if protect.state == StateTripped {
		m.mu.Unlock()
		return ErrAlreadyTripped
	}
	protect.state = StateTripped
	protect.trip = TripInfo{EngineID: id, Reason: reason, At: time.Now().UTC()}
	info := protect.trip
	m.mu.Unlock()
	if m.bus != nil {
		PublishTrip(m.bus, info)
	}
	return nil
}

func (m *Manager) Reset(id string) error {
	m.mu.Lock()
	protect, ok := m.protects[id]
	if !ok {
		m.mu.Unlock()
		return ErrNotRegistered
	}
	if protect.state != StateTripped {
		m.mu.Unlock()
		return ErrNotTripped
	}
	protect.state = StateReset
	m.mu.Unlock()
	if m.bus != nil {
		PublishReset(m.bus, id)
	}
	return nil
}

func (m *Manager) ReArm(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if protect, ok := m.protects[id]; ok {
		protect.state = StateArmed
	}
}

func (m *Manager) State(id string) State {
	m.mu.Lock()
	defer m.mu.Unlock()
	protect, ok := m.protects[id]
	if !ok {
		return StateArmed
	}
	return protect.state
}

func (m *Manager) TripInfo(id string) (TripInfo, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	protect, ok := m.protects[id]
	if !ok {
		return TripInfo{}, false
	}
	return protect.trip, protect.state == StateTripped
}

func (m *Manager) Snapshot() map[string]State {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make(map[string]State, len(m.protects))
	for id, protect := range m.protects {
		out[id] = protect.state
	}
	return out
}

func (m *Manager) Rebuild(states map[string]State) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for id, state := range states {
		protect, ok := m.protects[id]
		if !ok {
			continue
		}
		if state == StateTripped {
			protect.state = StateTripped
			continue
		}
		protect.state = StateReset
	}
}
