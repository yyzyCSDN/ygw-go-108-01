package auxp

import (
	"sort"
	"sync"
)

type State string

const (
	StateReady   State = "ready"
	StateRunning State = "running"
	StateFault   State = "fault"
)

type Machine struct {
	ID    string
	Load  float64
	State State
}

type OverloadHook func(id string, load float64)

type Manager struct {
	mu       sync.Mutex
	machines map[string]*Machine
	onLoad   OverloadHook
}

func NewManager() *Manager {
	return &Manager{
		machines: make(map[string]*Machine),
	}
}

func (m *Manager) Register(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.machines[id]; !ok {
		m.machines[id] = &Machine{ID: id, State: StateReady}
	}
}

func (m *Manager) SetOverloadHook(hook OverloadHook) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onLoad = hook
}

func (m *Manager) UpdateLoad(id string, load float64) {
	m.mu.Lock()
	machine, ok := m.machines[id]
	if !ok {
		m.mu.Unlock()
		return
	}
	machine.Load = load
	if IsOverloaded(load) {
		machine.State = StateFault
	} else if load > 0 {
		machine.State = StateRunning
	} else {
		machine.State = StateReady
	}
	m.mu.Unlock()
}

func (m *Manager) MonitorCycle() int {
	m.mu.Lock()
	hooks := make([]OverloadHook, 0, 1)
	if m.onLoad != nil {
		hooks = append(hooks, m.onLoad)
	}
	overloaded := make([]Machine, 0)
	for _, machine := range m.machines {
		if machine.State == StateFault {
			overloaded = append(overloaded, *machine)
		}
	}
	m.mu.Unlock()
	for _, machine := range overloaded {
		for _, hook := range hooks {
			hook(machine.ID, machine.Load)
		}
	}
	return len(overloaded)
}

func (m *Manager) Snapshot() []Machine {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Machine, 0, len(m.machines))
	for _, machine := range m.machines {
		out = append(out, *machine)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].ID < out[j].ID
	})
	return out
}

func (m *Manager) Load(id string) (float64, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	machine, ok := m.machines[id]
	if !ok {
		return 0, false
	}
	return machine.Load, true
}
