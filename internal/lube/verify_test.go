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

func newRecoveryTestMonitor(t *testing.T) *Monitor {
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

func TestRecoveryRebuildsFromLiveEngineState(t *testing.T) {
	mon := newRecoveryTestMonitor(t)
	if err := mon.UpdateTelemetry("ME1", 0.40, 60, 60); err != nil {
		t.Fatal(err)
	}
	if err := mon.StartEngine(context.Background(), "ME1"); err != nil {
		t.Fatal(err)
	}
	if err := mon.TripEngine("ME1", "oil_pressure_low"); err != nil {
		t.Fatal(err)
	}
	if err := mon.engine.BeginStop("ME1"); err != nil {
		t.Fatal(err)
	}
	if err := mon.engine.RampSpeed("ME1", 0); err != nil {
		t.Fatal(err)
	}
	if err := mon.engine.ConfirmStopped("ME1"); err != nil {
		t.Fatal(err)
	}
	if err := mon.ResetProtection("ME1"); err != nil {
		t.Fatal(err)
	}
	if mon.safety.State("ME1") != safety.StateReset {
		t.Fatalf("protection should be reset before recovery")
	}
	if err := mon.Recover(); err != nil {
		t.Fatal(err)
	}
	if mon.safety.State("ME1") == safety.StateTripped {
		t.Fatalf("recovery must rebuild from live engine state, not a stale snapshot")
	}
	if mon.engine.Trip("ME1") {
		t.Fatalf("recovered engine must not be marked tripped")
	}
}
