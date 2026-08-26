package lube

import (
	"testing"

	"shipengine/internal/alarm"
	"shipengine/internal/auxp"
	"shipengine/internal/engine"
	"shipengine/internal/event"
	"shipengine/internal/record"
	"shipengine/internal/safety"
)

func newEventTestMonitor(t *testing.T) *Monitor {
	t.Helper()
	bus := event.NewBus()
	rec, err := record.NewRecorder(t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	eng := engine.NewManager(engine.SimActuator{}, bus)
	saf := safety.NewManager(bus)
	alm := alarm.NewManager()
	auxm := auxp.NewManager()
	mon := NewMonitor(eng, saf, alm, rec, bus, auxm)
	if err := mon.Register("ME1"); err != nil {
		t.Fatal(err)
	}
	return mon
}

func TestStaleEventDoesNotOverrideNewState(t *testing.T) {
	mon := newEventTestMonitor(t)
	newer := event.New("ME1", 5, event.KindEngineState, engine.StateEvent{
		ID:    "ME1",
		State: engine.StateRunning,
		Speed: 480,
	})
	mon.HandleEvent(newer)
	state, stateErr := mon.engine.State("ME1")
	if stateErr != nil {
		t.Fatal(stateErr)
	}
	if state != engine.StateRunning {
		t.Fatalf("newer event must apply, got %s", state)
	}
	stale := event.New("ME1", 3, event.KindEngineState, engine.StateEvent{
		ID:    "ME1",
		State: engine.StateStandby,
		Speed: 0,
	})
	mon.HandleEvent(stale)
	state, stateErr = mon.engine.State("ME1")
	if stateErr != nil {
		t.Fatal(stateErr)
	}
	if state != engine.StateRunning {
		t.Fatalf("stale event must not override the newer state, got %s", state)
	}
}
