package engine

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"

	"shipengine/internal/event"
)

type State string

const (
	StateStandby  State = "standby"
	StateStarting State = "starting"
	StateRunning  State = "running"
	StateStopping State = "stopping"
)

type Mode string

const (
	ModeAuto  Mode = "auto"
	ModeLocal Mode = "local"
)

var (
	ErrNotFound      = errors.New("engine not found")
	ErrAlreadyStart  = errors.New("engine already starting or running")
	ErrNotRunning    = errors.New("engine not running")
	ErrNotStopping   = errors.New("engine not stopping")
	ErrNotStopped    = errors.New("engine not stopped")
	ErrStaleEvent    = errors.New("stale engine event")
	ErrStartRejected = errors.New("start rejected")
	ErrStopRejected  = errors.New("stop rejected")
)

type Status struct {
	ID      string
	State   State
	Speed   int
	Mode    Mode
	Trip    bool
	Seq     uint64
	Updated time.Time
}

type Actuator interface {
	Start(id string) error
	Stop(id string) error
	SetSpeed(id string, rpm int) error
}

type StateEvent struct {
	ID    string
	State State
	Speed int
}

type record struct {
	id    string
	state State
	speed int
	mode  Mode
	trip  bool
	seq   uint64
}

type Manager struct {
	mu           sync.Mutex
	actuator     Actuator
	bus          *event.Bus
	engines      map[string]*record
	order        *event.OrderGuard
	pressureSnap map[string]float64
	tripSnap     map[string]Status
}

func NewManager(actuator Actuator, bus *event.Bus) *Manager {
	return &Manager{
		actuator:     actuator,
		bus:          bus,
		engines:      make(map[string]*record),
		order:        event.NewOrderGuard(),
		pressureSnap: make(map[string]float64),
		tripSnap:     make(map[string]Status),
	}
}

func (m *Manager) Register(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.engines[id]; ok {
		return fmt.Errorf("engine %s already registered", id)
	}
	m.engines[id] = &record{id: id, state: StateStandby, mode: ModeAuto}
	return nil
}

func (m *Manager) Registered(id string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.engines[id]
	return ok
}

func (m *Manager) State(id string) (State, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.engines[id]
	if !ok {
		return "", ErrNotFound
	}
	return rec.state, nil
}

func (m *Manager) Speed(id string) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.engines[id]
	if !ok {
		return 0, ErrNotFound
	}
	return rec.speed, nil
}

func (m *Manager) Mode(id string) (Mode, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.engines[id]
	if !ok {
		return "", ErrNotFound
	}
	return rec.mode, nil
}

func (m *Manager) Trip(id string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.engines[id]
	if !ok {
		return false
	}
	return rec.trip
}

func (m *Manager) Stopped(id string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.engines[id]
	if !ok {
		return false
	}
	return rec.state == StateStandby && rec.speed == 0
}

func (m *Manager) Start(ctx context.Context, id string) error {
	m.mu.Lock()
	rec, ok := m.engines[id]
	if !ok {
		m.mu.Unlock()
		return ErrNotFound
	}
	if rec.state == StateStarting || rec.state == StateRunning {
		m.mu.Unlock()
		return ErrAlreadyStart
	}
	if rec.mode == ModeLocal {
		m.mu.Unlock()
		return fmt.Errorf("%w: local control engaged", ErrStartRejected)
	}
	rec.state = StateStarting
	m.mu.Unlock()
	if err := m.actuator.Start(id); err != nil {
		m.mu.Lock()
		rec.state = StateStandby
		m.mu.Unlock()
		return fmt.Errorf("%w: %v", ErrStartRejected, err)
	}
	if err := m.actuator.SetSpeed(id, CruiseSpeed); err != nil {
		m.mu.Lock()
		rec.state = StateStandby
		m.mu.Unlock()
		return fmt.Errorf("%w: %v", ErrStartRejected, err)
	}
	m.mu.Lock()
	rec.state = StateRunning
	rec.speed = CruiseSpeed
	rec.seq++
	m.mu.Unlock()
	return nil
}

func (m *Manager) BeginStop(id string) error {
	m.mu.Lock()
	rec, ok := m.engines[id]
	if !ok {
		m.mu.Unlock()
		return ErrNotFound
	}
	if rec.state != StateRunning {
		m.mu.Unlock()
		return ErrNotRunning
	}
	rec.state = StateStopping
	rec.seq++
	m.mu.Unlock()
	if err := m.actuator.Stop(id); err != nil {
		m.mu.Lock()
		rec.state = StateRunning
		m.mu.Unlock()
		return fmt.Errorf("%w: %v", ErrStopRejected, err)
	}
	return nil
}

func (m *Manager) ConfirmStopped(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.engines[id]
	if !ok {
		return ErrNotFound
	}
	if rec.state != StateStopping {
		return ErrNotStopping
	}
	if rec.speed != 0 {
		return ErrNotStopped
	}
	rec.state = StateStandby
	rec.seq++
	return nil
}

func (m *Manager) CancelStop(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.engines[id]
	if !ok {
		return ErrNotFound
	}
	if rec.state != StateStopping {
		return ErrNotStopping
	}
	rec.state = StateStandby
	rec.speed = 0
	rec.seq++
	return nil
}

func (m *Manager) RampSpeed(id string, rpm int) error {
	rpm = ClampRPM(rpm)
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.engines[id]
	if !ok {
		return ErrNotFound
	}
	rec.speed = rpm
	rec.seq++
	return nil
}

func (m *Manager) DispatchSpeed(id string, rpm int) error {
	rpm = ClampRPM(rpm)
	m.mu.Lock()
	rec, ok := m.engines[id]
	if !ok {
		m.mu.Unlock()
		return ErrNotFound
	}
	if rec.mode == ModeLocal {
		m.mu.Unlock()
		return nil
	}
	m.mu.Unlock()
	if err := m.actuator.SetSpeed(id, rpm); err != nil {
		return err
	}
	m.mu.Lock()
	rec.speed = rpm
	rec.seq++
	m.mu.Unlock()
	return nil
}

func (m *Manager) AdjustSpeed(id string, pressure float64) error {
	setpoint := SpeedSetpoint(pressure)
	if setpoint == 0 {
		return nil
	}
	return m.DispatchSpeed(id, setpoint)
}

func (m *Manager) SetLocal(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.engines[id]
	if !ok {
		return ErrNotFound
	}
	rec.mode = ModeLocal
	rec.seq++
	return nil
}

func (m *Manager) SetAuto(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.engines[id]
	if !ok {
		return ErrNotFound
	}
	rec.mode = ModeAuto
	rec.seq++
	return nil
}

func (m *Manager) SetTrip(id string, tripped bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.engines[id]
	if !ok {
		return ErrNotFound
	}
	rec.trip = tripped
	rec.seq++
	if tripped {
		m.tripSnap[id] = Status{
			ID:    rec.id,
			State: rec.state,
			Speed: rec.speed,
			Mode:  rec.mode,
			Trip:  true,
			Seq:   rec.seq,
		}
	}
	return nil
}

func (m *Manager) CaptureTripSnapshot(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.engines[id]
	if !ok {
		return ErrNotFound
	}
	m.tripSnap[id] = Status{
		ID:    rec.id,
		State: rec.state,
		Speed: rec.speed,
		Mode:  rec.mode,
		Trip:  rec.trip,
		Seq:   rec.seq,
	}
	return nil
}

func (m *Manager) TripSnapshot() []Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Status, 0, len(m.tripSnap))
	for _, status := range m.tripSnap {
		out = append(out, status)
	}
	return out
}

func (m *Manager) ApplyEvent(ev event.Event) error {
	payload, ok := ev.Payload.(StateEvent)
	if !ok {
		return ErrStaleEvent
	}
	if !m.order.Accept(payload.ID, ev.Seq) {
		return ErrStaleEvent
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.engines[payload.ID]
	if !ok {
		return ErrNotFound
	}
	rec.state = payload.State
	rec.speed = payload.Speed
	rec.seq = ev.Seq
	return nil
}

func (m *Manager) SnapshotAll() []Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Status, 0, len(m.engines))
	for _, rec := range m.engines {
		out = append(out, Status{
			ID:      rec.id,
			State:   rec.state,
			Speed:   rec.speed,
			Mode:    rec.mode,
			Trip:    rec.trip,
			Seq:     rec.seq,
			Updated: time.Now().UTC(),
		})
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].ID < out[j].ID
	})
	return out
}

func (m *Manager) Rebuild(statuses []Status) {
	latest := LatestBySeq(statuses)
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, status := range latest {
		rec, ok := m.engines[status.ID]
		if !ok {
			continue
		}
		rec.state = status.State
		rec.speed = status.Speed
		rec.mode = status.Mode
		rec.trip = status.Trip
		rec.seq = status.Seq
	}
}

func (m *Manager) EngineCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.engines)
}
