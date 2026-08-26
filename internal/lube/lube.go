package lube

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"shipengine/internal/alarm"
	"shipengine/internal/auxp"
	"shipengine/internal/engine"
	"shipengine/internal/event"
	"shipengine/internal/record"
	"shipengine/internal/safety"
)

var (
	ErrEngineNotStopped   = errors.New("engine not stopped before reset")
	ErrPressureLow        = errors.New("oil pressure below start limit")
	ErrStopConfirmTimeout = errors.New("stop speed confirmation timed out")
	ErrDuplicateCommand   = errors.New("duplicate command")
	ErrUnknownAction      = errors.New("unknown command action")
)

const StartPressureLimit = 0.25

type Command struct {
	ID     string
	Action string
	Seq    uint64
}

type Option func(*Monitor)

func WithConfirmTimeout(timeout time.Duration) Option {
	return func(m *Monitor) {
		if timeout > 0 {
			m.confirmTimeout = timeout
		}
	}
}

type waitResult struct {
	ok  bool
	err error
}

type Monitor struct {
	mu sync.Mutex

	engine *engine.Manager
	safety *safety.Manager
	alarm  *alarm.Manager
	rec    *record.Recorder
	auxm   *auxp.Manager

	sensors        map[string]*sensors
	commands       map[string]uint64
	trips          map[string]string
	pendingRecords []record.Entry
	eventOrder     *event.OrderGuard
	duplicateRejects int
	staleEvents    int
	appliedEvents  int
	eventApplyFaults int
	governorYields int
	governorFaults int
	recordFlushes  int
	openSessions   []*record.Session

	confirmTimeout time.Duration
	waitInterval   time.Duration
	after          func(time.Duration) <-chan time.Time
	now            func() time.Time
}

func NewMonitor(
	eng *engine.Manager,
	saf *safety.Manager,
	alm *alarm.Manager,
	rec *record.Recorder,
	bus *event.Bus,
	auxm *auxp.Manager,
	opts ...Option,
) *Monitor {
	m := &Monitor{
		engine:         eng,
		safety:         saf,
		alarm:          alm,
		rec:            rec,
		auxm:           auxm,
		sensors:        make(map[string]*sensors),
		commands:       make(map[string]uint64),
		trips:          make(map[string]string),
		eventOrder:     event.NewOrderGuard(),
		confirmTimeout: 8 * time.Second,
		waitInterval:   50 * time.Millisecond,
		after:          time.After,
		now:            time.Now,
	}
	for _, opt := range opts {
		opt(m)
	}
	m.auxm.SetOverloadHook(m.onAuxOverload)
	if bus != nil {
		bus.Subscribe(event.KindEngineState, m.HandleEvent)
	}
	return m
}

func (m *Monitor) onAuxOverload(id string, load float64) {
	m.alarm.Raise(id, alarm.LevelWarning, auxp.AlarmKind, auxp.OverloadMessage(id, load))
	m.recordFor(id, "aux_overload", auxp.LoadLevel(load))
}

func (m *Monitor) Register(id string) error {
	if err := m.engine.Register(id); err != nil {
		return err
	}
	m.safety.Register(id)
	m.mu.Lock()
	m.sensors[id] = &sensors{pressure: 0.40, oilTemp: 60, coolant: 60}
	m.commands[id] = 0
	m.mu.Unlock()
	return nil
}

func (m *Monitor) UpdateTelemetry(id string, pressure float64, oilTemp float64, coolant float64) error {
	m.mu.Lock()
	sensor, ok := m.sensors[id]
	if !ok {
		m.mu.Unlock()
		return fmt.Errorf("monitor: engine %s not registered", id)
	}
	sensor.update(pressure, oilTemp, coolant)
	m.mu.Unlock()
	return nil
}

func (m *Monitor) livePressure(id string) (float64, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	sensor, ok := m.sensors[id]
	if !ok {
		return 0, false
	}
	return sensor.pressure, true
}

func (m *Monitor) sensorsFor(id string) *sensors {
	m.mu.Lock()
	defer m.mu.Unlock()
	sensor, ok := m.sensors[id]
	if !ok {
		sensor = &sensors{pressure: 0.40, oilTemp: 60, coolant: 60}
		m.sensors[id] = sensor
	}
	return sensor
}

func (m *Monitor) EvaluateAlarm(id string) []alarm.Alarm {
	sensor := m.sensorsFor(id)
	snap := sensor.live()
	return m.alarm.Evaluate(id, snap)
}

func (m *Monitor) StartEngine(ctx context.Context, id string) error {
	pressure, ok := m.livePressure(id)
	if !ok {
		return fmt.Errorf("monitor: engine %s not registered", id)
	}
	if pressure < StartPressureLimit {
		return ErrPressureLow
	}
	m.recordFor(id, "start_request", "备车启动指令已受理")
	if err := m.engine.Start(ctx, id); err != nil {
		m.recordFor(id, "start_failed", err.Error())
		return err
	}
	state, stateErr := m.engine.State(id)
	if stateErr != nil {
		return stateErr
	}
	if state != engine.StateRunning {
		return fmt.Errorf("monitor: engine %s did not reach running state", id)
	}
	m.safety.ReArm(id)
	m.recordFor(id, "start", "备车启动完成")
	return nil
}

func (m *Monitor) DispatchCommand(cmd Command) error {
	m.mu.Lock()
	last := m.commands[cmd.ID]
	if cmd.Seq <= last {
		m.mu.Unlock()
		m.duplicateRejects++
		return ErrDuplicateCommand
	}
	m.commands[cmd.ID] = cmd.Seq
	m.mu.Unlock()
	ctx := context.Background()
	switch cmd.Action {
	case "start":
		return m.StartEngine(ctx, cmd.ID)
	case "stop":
		return m.StopEngine(ctx, cmd.ID)
	case "reset":
		return m.ResetProtection(cmd.ID)
	case "local":
		return m.SetLocal(cmd.ID)
	case "auto":
		return m.SetAuto(cmd.ID)
	default:
		return fmt.Errorf("%w: %s", ErrUnknownAction, cmd.Action)
	}
}

func (m *Monitor) DuplicateRejects() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.duplicateRejects
}

func (m *Monitor) StopEngine(ctx context.Context, id string) error {
	if err := m.engine.BeginStop(id); err != nil {
		return err
	}
	m.recordFor(id, "stop", "停车指令已发出")
	stopCtx, cancel := context.WithTimeout(ctx, m.confirmTimeout)
	ok, err := m.waitForStop(stopCtx, id)
	if err != nil {
		cancel()
		_ = m.engine.CancelStop(id)
		m.recordFor(id, "stop_timeout", "转速确认超时，停车中止")
		m.record("stop_flow", "停车等待已退出")
		return err
	}
	cancel()
	if !ok {
		_ = m.engine.CancelStop(id)
		m.recordFor(id, "stop_timeout", "转速确认超时，停车未完成")
		m.record("stop_flow", "停车等待未完成已退出")
		return ErrStopConfirmTimeout
	}
	m.recordFor(id, "stopped", "主机停转确认完成")
	return nil
}

func (m *Monitor) waitForStop(ctx context.Context, id string) (bool, error) {
	result := make(chan waitResult, 1)
	done := make(chan struct{})
	defer close(done)
	go func() {
		for {
			select {
			case <-ctx.Done():
				result <- waitResult{ok: false, err: ctx.Err()}
				return
			case <-done:
				return
			case <-m.after(m.waitInterval):
				speed, err := m.engine.Speed(id)
				if err != nil {
					result <- waitResult{ok: false, err: err}
					return
				}
				if speed <= 0 {
					if err := m.engine.ConfirmStopped(id); err != nil {
						result <- waitResult{ok: false, err: err}
						return
					}
					result <- waitResult{ok: true}
					return
				}
			}
		}
	}()
	select {
	case <-ctx.Done():
		m.recordFor(id, "stop_confirm_timeout", "转速确认超时")
		m.record("stop_wait", "超时未确认")
		return false, ErrStopConfirmTimeout
	case res := <-result:
		return res.ok, res.err
	}
}

func (m *Monitor) ResetProtection(id string) error {
	if !m.engine.Stopped(id) {
		state, _ := m.engine.State(id)
		m.recordFor(id, "reset_blocked", fmt.Sprintf("主机未停转，当前状态 %s", state))
		return ErrEngineNotStopped
	}
	if err := m.safety.Reset(id); err != nil {
		return err
	}
	if err := m.engine.SetTrip(id, false); err != nil {
		return err
	}
	m.alarm.Clear(id, alarm.KindTripActive)
	m.alarm.Clear(id, alarm.KindOilPressureLow)
	m.recordFor(id, "reset", "保护复位完成")
	m.record("reset_gate", "复位前停转校验通过")
	return nil
}

func (m *Monitor) SetLocal(id string) error {
	if err := m.engine.SetLocal(id); err != nil {
		return err
	}
	m.recordFor(id, "local", "机旁操纵已接管")
	return nil
}

func (m *Monitor) SetAuto(id string) error {
	if err := m.engine.SetAuto(id); err != nil {
		return err
	}
	m.recordFor(id, "auto", "恢复集控")
	return nil
}

func (m *Monitor) TripEngine(id string, reason string) error {
	if err := m.safety.Trip(id, reason); err != nil {
		return err
	}
	_ = m.engine.SetTrip(id, true)
	m.mu.Lock()
	m.trips[id] = reason
	m.mu.Unlock()
	m.alarm.Raise(id, alarm.LevelFatal, alarm.KindTripActive, "自动停车保护动作")
	m.recordFor(id, "trip", reason)
	return nil
}

func (m *Monitor) Recover() error {
	live := m.engine.SnapshotAll()
	m.engine.Rebuild(live)
	m.rebuildProtections(live)
	m.syncTripMirror(live)
	m.alarm.ClearAll()
	m.record("recovery", "按现场状态重建完成")
	return nil
}

func (m *Monitor) HandleEvent(ev event.Event) {
	switch ev.Kind {
	case event.KindEngineState:
		if !m.eventOrder.Accept(ev.ID, ev.Seq) {
			m.mu.Lock()
			m.staleEvents++
			m.mu.Unlock()
			m.recordFor(ev.ID, "stale_event", fmt.Sprintf("事件序号 %d 已过期", ev.Seq))
			return
		}
		if err := m.engine.ApplyEvent(ev); err != nil {
			m.mu.Lock()
			m.eventApplyFaults++
			m.mu.Unlock()
			m.recordFor(ev.ID, "event_apply_fault", err.Error())
			return
		}
		m.mu.Lock()
		m.appliedEvents++
		m.mu.Unlock()
	}
}

func (m *Monitor) StaleEventCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.staleEvents
}

func (m *Monitor) AppliedEvents() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.appliedEvents
}

func (m *Monitor) EventApplyFaults() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.eventApplyFaults
}

func (m *Monitor) TripReason(id string) (string, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	reason, ok := m.trips[id]
	return reason, ok
}
