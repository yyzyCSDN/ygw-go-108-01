package lube

import (
	"context"
	"testing"

	"shipengine/internal/alarm"
	"shipengine/internal/auxp"
	"shipengine/internal/engine"
	"shipengine/internal/event"
	"shipengine/internal/record"
	"shipengine/internal/safety"
)

type countingActuator struct {
	starts int
	stops  int
	speeds int
}

func (c *countingActuator) Start(id string) error {
	c.starts++
	return nil
}

func (c *countingActuator) Stop(id string) error {
	c.stops++
	return nil
}

func (c *countingActuator) SetSpeed(id string, rpm int) error {
	c.speeds++
	return nil
}

func newCountTestMonitor(t *testing.T, act engine.Actuator) (*Monitor, *countingActuator) {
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
	return mon, act.(*countingActuator)
}

func TestLocalControlStopsAutoSpeed(t *testing.T) {
	act := &countingActuator{}
	mon, counter := newCountTestMonitor(t, act)
	if err := mon.UpdateTelemetry("ME1", 0.40, 60, 60); err != nil {
		t.Fatal(err)
	}
	if err := mon.StartEngine(context.Background(), "ME1"); err != nil {
		t.Fatal(err)
	}
	if err := mon.SetLocal("ME1"); err != nil {
		t.Fatal(err)
	}
	before := counter.speeds
	mon.GoTick()
	if counter.speeds != before {
		t.Fatalf("auto governor must yield while local control is engaged")
	}
}
