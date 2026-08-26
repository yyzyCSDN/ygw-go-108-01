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

func newResetTestMonitor(t *testing.T) *Monitor {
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

func TestEngineStoppedRequiredBeforeReset(t *testing.T) {
	mon := newResetTestMonitor(t)
	if err := mon.UpdateTelemetry("ME1", 0.40, 60, 60); err != nil {
		t.Fatal(err)
	}
	if err := mon.StartEngine(context.Background(), "ME1"); err != nil {
		t.Fatal(err)
	}
	if err := mon.TripEngine("ME1", "oil_pressure_low"); err != nil {
		t.Fatal(err)
	}
	err := mon.ResetProtection("ME1")
	if err == nil {
		t.Fatalf("reset must be rejected while the engine is still turning")
	}
	if mon.safety.State("ME1") != safety.StateTripped {
		t.Fatalf("protection must stay tripped when reset is rejected")
	}
}
