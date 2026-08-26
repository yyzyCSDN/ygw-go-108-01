package lube

import (
	"context"
	"errors"
	"testing"
	"time"

	"shipengine/internal/alarm"
	"shipengine/internal/auxp"
	"shipengine/internal/engine"
	"shipengine/internal/event"
	"shipengine/internal/record"
	"shipengine/internal/safety"
)

// newTestMonitor wires a Monitor to real subsystems but with a short
// stop-confirmation timeout, so the reset guard can be exercised without
// waiting on wall-clock timing.
func newTestMonitor(t *testing.T) (*Monitor, *engine.Manager) {
	t.Helper()
	bus := event.NewBus()
	rec, err := record.NewRecorder(t.TempDir(), bus)
	if err != nil {
		t.Fatalf("NewRecorder: %v", err)
	}
	t.Cleanup(func() { _ = rec.Close() })
	eng := engine.NewManager(engine.SimActuator{}, bus)
	alm := alarm.NewManager()
	saf := safety.NewManager(bus)
	auxm := auxp.NewManager()
	mon := NewMonitor(eng, saf, alm, rec, bus, auxm,
		WithConfirmTimeout(200*time.Millisecond),
	)
	mon.now = func() time.Time { return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC) }
	mon.after = func(time.Duration) <-chan time.Time { return nil }
	if err := mon.Register("ME1"); err != nil {
		t.Fatalf("Register: %v", err)
	}
	return mon, eng
}

// startRunning moves an already-registered engine into the running state at
// cruise speed.
func startRunning(t *testing.T, eng *engine.Manager, id string) {
	t.Helper()
	if err := eng.Start(context.Background(), id); err != nil {
		t.Fatalf("Start: %v", err)
	}
}

// TripEngine leaves the main engine still spinning: it sets the trip flag but
// does not stop the shaft. This is exactly the "主机还在转" hazard the reset
// guard must defend against.

func TestResetBlockedWhileEngineStillSpinning(t *testing.T) {
	mon, eng := newTestMonitor(t)
	startRunning(t, eng, "ME1")

	// Auto-trip while the engine is still running at cruise speed.
	if err := mon.TripEngine("ME1", "oil_pressure_low"); err != nil {
		t.Fatalf("TripEngine: %v", err)
	}

	// Sanity: the engine is tripped AND still spinning.
	if got := eng.Trip("ME1"); !got {
		t.Fatal("engine should be marked tripped")
	}
	if speed, _ := eng.Speed("ME1"); speed != engine.CruiseSpeed {
		t.Fatalf("engine speed = %d, want %d (engine must still be spinning)", speed, engine.CruiseSpeed)
	}

	// Engineer hits reset before confirming the shaft has stopped. This MUST
	// be rejected: the protection must not be cleared while the main engine
	// is still turning.
	err := mon.ResetProtection("ME1")
	if !errors.Is(err, ErrEngineNotStopped) {
		t.Fatalf("ResetProtection: err = %v, want ErrEngineNotStopped", err)
	}
	// Protection remains tripped — it was not cleared.
	if got := mon.safety.State("ME1"); got != safety.StateTripped {
		t.Fatalf("protection state = %s, want tripped (reset must not be granted)", got)
	}
	if got := eng.Trip("ME1"); !got {
		t.Fatal("engine trip flag must remain set after rejected reset")
	}
}

func TestResetAllowedAfterEngineStopped(t *testing.T) {
	mon, eng := newTestMonitor(t)
	startRunning(t, eng, "ME1")

	if err := mon.TripEngine("ME1", "oil_pressure_low"); err != nil {
		t.Fatalf("TripEngine: %v", err)
	}

	// Now actually stop the shaft: begin stop, drain speed to zero, confirm.
	if err := eng.BeginStop("ME1"); err != nil {
		t.Fatalf("BeginStop: %v", err)
	}
	if err := eng.RampSpeed("ME1", 0); err != nil {
		t.Fatalf("RampSpeed: %v", err)
	}
	if err := eng.ConfirmStopped("ME1"); err != nil {
		t.Fatalf("ConfirmStopped: %v", err)
	}

	// Shaft is stopped → reset is permitted.
	if err := mon.ResetProtection("ME1"); err != nil {
		t.Fatalf("ResetProtection after stop: err = %v, want nil", err)
	}
	if got := mon.safety.State("ME1"); got != safety.StateReset {
		t.Fatalf("protection state = %s, want reset", got)
	}
	if got := eng.Trip("ME1"); got {
		t.Fatal("engine trip flag must be cleared after reset")
	}
}

func TestEngineStoppedHelper(t *testing.T) {
	_, eng := newTestMonitor(t)
	// Standby, zero speed → stopped.
	if !eng.Stopped("ME1") {
		t.Fatal("standby engine at 0 rpm should count as stopped")
	}
	// Running at cruise → not stopped.
	startRunning(t, eng, "ME1")
	if eng.Stopped("ME1") {
		t.Fatal("running engine must not count as stopped")
	}
}
