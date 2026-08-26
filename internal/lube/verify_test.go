package lube

import (
	"context"
	"testing"
	"time"

	"shipengine/internal/alarm"
	"shipengine/internal/auxp"
	"shipengine/internal/engine"
	"shipengine/internal/event"
	"shipengine/internal/record"
	"shipengine/internal/safety"
)

type stuckActuator struct{}

func (stuckActuator) Start(id string) error {
	return nil
}

func (stuckActuator) Stop(id string) error {
	return nil
}

func (stuckActuator) SetSpeed(id string, rpm int) error {
	return nil
}

func newTimeoutTestMonitor(t *testing.T) (*Monitor, *record.Recorder) {
	t.Helper()
	bus := event.NewBus()
	rec, err := record.NewRecorder(t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	eng := engine.NewManager(stuckActuator{}, bus)
	saf := safety.NewManager(bus)
	alm := alarm.NewManager()
	auxm := auxp.NewManager()
	mon := NewMonitor(eng, saf, alm, rec, bus, auxm)
	if err := mon.Register("ME1"); err != nil {
		t.Fatal(err)
	}
	return mon, rec
}

func TestSpeedConfirmTimeoutNotSuccess(t *testing.T) {
	mon, rec := newTimeoutTestMonitor(t)
	mon.confirmTimeout = 50 * time.Millisecond
	mon.waitInterval = 5 * time.Millisecond
	if err := mon.UpdateTelemetry("ME1", 0.40, 60, 60); err != nil {
		t.Fatal(err)
	}
	if err := mon.StartEngine(context.Background(), "ME1"); err != nil {
		t.Fatal(err)
	}
	if err := mon.TripEngine("ME1", "oil_pressure_low"); err != nil {
		t.Fatal(err)
	}
	_ = mon.StopEngine(context.Background(), "ME1")
	mon.MonitorTick()
	last := ""
	for _, entry := range rec.Tail(100) {
		if entry.EngineID == "ME1" {
			last = entry.Kind
		}
	}
	if last == "stopped" {
		t.Fatalf("speed confirm timeout must not be recorded as a successful stop")
	}
	if last != "stop_timeout" {
		t.Fatalf("expected stop_timeout record, got %q", last)
	}
}
