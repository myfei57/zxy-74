package pump

import (
	"testing"

	"steelpickle/internal/event"
	"steelpickle/internal/pickle"
	"steelpickle/internal/store"
)

func newTestPump(t *testing.T, stopped func() bool) (*Pump, *pickle.Tank) {
	t.Helper()
	st, err := store.NewFileStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bus := event.NewBus()
	tank := pickle.New(st, bus)
	if stopped == nil {
		stopped = func() bool { return true }
	}
	return New(tank, st, bus, stopped), tank
}

// A pump must not start while the tank level is unconfirmed (below minimum).
// This is the acid-circulation start path: LevelCheck gates LevelOK, which
// gates StartGate, which gates Start.
func TestStartBlockedByLowLevel(t *testing.T) {
	p, tank := newTestPump(t, nil)
	if err := tank.LevelCheck(1.0); err != nil { // below minLevel 2.5
		t.Fatal(err)
	}
	if tank.LevelOK() {
		t.Fatalf("level should not be OK below minimum")
	}
	if err := p.StartGate(); err != ErrLevelLow {
		t.Fatalf("StartGate = %v, want ErrLevelLow", err)
	}
	if err := p.Start(); err != ErrLevelLow {
		t.Fatalf("Start = %v, want ErrLevelLow", err)
	}
	if p.Running() {
		t.Fatalf("pump must not be running against a low level")
	}
}

// Once the level is confirmed above minimum, the pump may start normally.
func TestStartAllowedAfterLevelConfirmed(t *testing.T) {
	p, tank := newTestPump(t, nil)
	if err := tank.LevelCheck(4.0); err != nil { // above minLevel 2.5
		t.Fatal(err)
	}
	if !tank.LevelOK() {
		t.Fatalf("level should be OK above minimum")
	}
	if err := p.StartGate(); err != nil {
		t.Fatalf("StartGate = %v, want nil", err)
	}
	if err := p.Start(); err != nil {
		t.Fatalf("Start = %v, want nil", err)
	}
	if !p.Running() {
		t.Fatalf("pump should be running after a clean start")
	}
}

// Resume (the restart path) must share the start interlock: a pump that was
// running before a restart must not spin up again against an unconfirmed
// low level, or it runs dry and burns its seal. After a restart the pump
// is freshly constructed (not running), so Resume is the path that would
// spin it back up — and it must be blocked by the level interlock.
func TestResumeBlockedByLowLevel(t *testing.T) {
	p, tank := newTestPump(t, nil)
	// Simulate a restart: the level is low on recovery, and the pump (fresh
	// after restart) is asked to resume.
	if err := tank.LevelCheck(1.0); err != nil { // level falls, alarm raised
		t.Fatal(err)
	}
	if err := p.Resume(); err != ErrLevelLow {
		t.Fatalf("Resume = %v, want ErrLevelLow", err)
	}
	if p.Running() {
		t.Fatalf("pump must not resume against a low level")
	}
}

// Resume succeeds once the level is re-confirmed above minimum.
func TestResumeAllowedAfterLevelReconfirmed(t *testing.T) {
	p, tank := newTestPump(t, nil)
	if err := tank.LevelCheck(4.0); err != nil {
		t.Fatal(err)
	}
	if err := p.Start(); err != nil {
		t.Fatal(err)
	}
	if err := tank.LevelCheck(1.0); err != nil {
		t.Fatal(err)
	}
	if err := p.Resume(); err != ErrLevelLow {
		t.Fatalf("Resume = %v, want ErrLevelLow", err)
	}
	// Operator tops up the tank and re-samples; the interlock lifts.
	if err := tank.LevelCheck(3.0); err != nil {
		t.Fatal(err)
	}
	if err := p.Resume(); err != nil {
		t.Fatalf("Resume = %v, want nil", err)
	}
	if !p.Running() {
		t.Fatalf("pump should be running after a resumed start")
	}
}
