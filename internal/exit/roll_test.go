package exit

import (
	"errors"
	"testing"

	"steelpickle/internal/event"
	"steelpickle/internal/pickle"
	"steelpickle/internal/store"
	"steelpickle/internal/strip"
)

func newExitForTest(t *testing.T) (*Exit, *pickle.Tank) {
	t.Helper()
	st, err := store.NewFileStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bus := event.NewBus()
	tank := pickle.New(st, bus)
	str := strip.New(st, nil, nil)
	return New(tank, str, st, bus), tank
}

// While the rinse spray is running the squeeze roll must not lift, otherwise
// the strip carries acid into the dryer and corrodes the furnace entry.
func TestSqueezeRollLiftBlockedWhileRinsing(t *testing.T) {
	e, tank := newExitForTest(t)
	if err := tank.Rinse(); err != nil {
		t.Fatal(err)
	}
	if err := e.SqueezeRollLift(); !errors.Is(err, ErrRinseActive) {
		t.Fatalf("want ErrRinseActive, got %v", err)
	}
	if e.RollUp() {
		t.Fatal("roll lifted while rinse still active")
	}
}

// Once the rinse spray has stopped the roll may lift.
func TestSqueezeRollLiftAllowedAfterRinseStop(t *testing.T) {
	e, tank := newExitForTest(t)
	if err := tank.Rinse(); err != nil {
		t.Fatal(err)
	}
	if err := tank.RinseStop(); err != nil {
		t.Fatal(err)
	}
	if err := e.SqueezeRollLift(); err != nil {
		t.Fatalf("want nil, got %v", err)
	}
	if !e.RollUp() {
		t.Fatal("roll should be up after lift")
	}
}

// RecoverLift runs during line recovery and must honour the same interlock.
func TestRecoverLiftBlockedWhileRinsing(t *testing.T) {
	e, tank := newExitForTest(t)
	if err := tank.Rinse(); err != nil {
		t.Fatal(err)
	}
	if err := e.RecoverLift(); !errors.Is(err, ErrRinseActive) {
		t.Fatalf("want ErrRinseActive, got %v", err)
	}
	if e.RollUp() {
		t.Fatal("roll lifted during recovery while rinse still active")
	}
}
