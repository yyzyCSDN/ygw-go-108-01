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

type startCountActuator struct {
	starts int
}

func (c *startCountActuator) Start(id string) error {
	c.starts++
	return nil
}

func (c *startCountActuator) Stop(id string) error {
	return nil
}

func (c *startCountActuator) SetSpeed(id string, rpm int) error {
	return nil
}

func newDupTestMonitor(t *testing.T, act engine.Actuator) *Monitor {
	t.Helper()
	bus := event.NewBus()
	rec, err := record.NewRecorder(t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	eng := engine.NewManager(act, bus)
	saf := safety.NewManager(bus)
	alm := alarm.NewManager()
	auxm := auxp.NewManager()
	mon := NewMonitor(eng, saf, alm, rec, bus, auxm)
	if err := mon.Register("ME1"); err != nil {
		t.Fatal(err)
	}
	return mon
}

func TestDuplicateStartCommandIgnored(t *testing.T) {
	act := &startCountActuator{}
	mon := newDupTestMonitor(t, act)
	if err := mon.UpdateTelemetry("ME1", 0.40, 60, 60); err != nil {
		t.Fatal(err)
	}
	cmd := Command{ID: "ME1", Action: "start", Seq: 7}
	if err := mon.DispatchCommand(cmd); err != nil {
		t.Fatal(err)
	}
	if act.starts != 1 {
		t.Fatalf("expected one start actuation, got %d", act.starts)
	}
	if err := mon.DispatchCommand(cmd); err == nil {
		t.Fatalf("duplicate command must be rejected")
	}
	if act.starts != 1 {
		t.Fatalf("duplicate start command must not re-actuate, got %d", act.starts)
	}
}
