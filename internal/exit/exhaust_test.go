package exit

import (
	"testing"

	"steelpickle/internal/event"
	"steelpickle/internal/pickle"
	"steelpickle/internal/store"
	"steelpickle/internal/strip"
)

func newExit(t *testing.T) *Exit {
	t.Helper()
	st, err := store.NewFileStore(t.TempDir())
	if err != nil {
		t.Fatalf("file store: %v", err)
	}
	bus := event.NewBus()
	tank := pickle.New(st, bus)
	strp := strip.New(st, func() float64 { return 1 }, nil)
	return New(tank, strp, st, bus)
}

// TestExhaustOKReflectsEstablishedState is the regression for the fault where
// ExhaustOK() reported a hard-coded true value, defeating the dryer interlock.
func TestExhaustOKReflectsEstablishedState(t *testing.T) {
	e := newExit(t)
	if e.ExhaustOK() {
		t.Fatal("ExhaustOK() = true before ExhaustEstablish(), want false")
	}
	if err := e.ExhaustEstablish(); err != nil {
		t.Fatalf("ExhaustEstablish(): %v", err)
	}
	if !e.ExhaustOK() {
		t.Fatal("ExhaustOK() = false after ExhaustEstablish(), want true")
	}
}
