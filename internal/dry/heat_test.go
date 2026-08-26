package dry

import (
	"errors"
	"testing"

	"steelpickle/internal/event"
	"steelpickle/internal/store"
)

func newDryer(t *testing.T, exhaustOK func() bool) *Dryer {
	t.Helper()
	st, err := store.NewFileStore(t.TempDir())
	if err != nil {
		t.Fatalf("file store: %v", err)
	}
	return New(exhaustOK, st, event.NewBus())
}

// TestHeatBlockedBeforeExhaust is the regression for the "acid mist condenses on
// the strip" fault: the heater must not come on before exhaust is established.
func TestHeatBlockedBeforeExhaust(t *testing.T) {
	d := newDryer(t, func() bool { return false })
	if err := d.Heat(); !errors.Is(err, ErrNoExhaust) {
		t.Fatalf("Heat() before exhaust: err = %v, want ErrNoExhaust", err)
	}
	if d.Heating() {
		t.Fatal("heater energized before exhaust was established")
	}
	if d.HeatCycles() != 0 {
		t.Fatalf("heatCycles = %d, want 0", d.HeatCycles())
	}
}

func TestHeatAllowedAfterExhaust(t *testing.T) {
	d := newDryer(t, func() bool { return true })
	if err := d.Heat(); err != nil {
		t.Fatalf("Heat() after exhaust: %v", err)
	}
	if !d.Heating() {
		t.Fatal("heater did not energize after exhaust was established")
	}
	if d.Temp() != 120 {
		t.Fatalf("temp = %v, want 120", d.Temp())
	}
	if d.HeatCycles() != 1 {
		t.Fatalf("heatCycles = %d, want 1", d.HeatCycles())
	}
}

func TestHeatGateNilExhaust(t *testing.T) {
	d := newDryer(t, nil) // fail-safe: no exhaust provider means no heat
	if err := d.HeatGate(); !errors.Is(err, ErrNoExhaust) {
		t.Fatalf("nil exhaust: err = %v, want ErrNoExhaust", err)
	}
}

func TestHeatFallsAwayWhenExhaustLost(t *testing.T) {
	established := true
	d := newDryer(t, func() bool { return established })
	if err := d.Heat(); err != nil {
		t.Fatalf("Heat() with exhaust: %v", err)
	}
	established = false // exhaust drops out mid-session
	if err := d.Heat(); !errors.Is(err, ErrNoExhaust) {
		t.Fatalf("Heat() after exhaust lost: err = %v, want ErrNoExhaust", err)
	}
}

// TestReheatBlockedBeforeExhaust is the regression for "故障复位后再升温还是这个现象":
// the reheat path (used after a fault reset) must honour the same interlock.
func TestReheatBlockedBeforeExhaust(t *testing.T) {
	d := newDryer(t, func() bool { return false })
	if err := d.Reheat(); !errors.Is(err, ErrNoExhaust) {
		t.Fatalf("Reheat() before exhaust: err = %v, want ErrNoExhaust", err)
	}
	if d.Heating() {
		t.Fatal("heater energized via Reheat before exhaust was established")
	}
}

func TestReheatAllowedAfterExhaust(t *testing.T) {
	d := newDryer(t, func() bool { return true })
	if err := d.Reheat(); err != nil {
		t.Fatalf("Reheat() after exhaust: %v", err)
	}
	if !d.Heating() {
		t.Fatal("heater did not energize via Reheat after exhaust was established")
	}
}

func TestHeatProfileBlockedBeforeExhaust(t *testing.T) {
	d := newDryer(t, func() bool { return false })
	if _, err := d.HeatProfile(120); !errors.Is(err, ErrNoExhaust) {
		t.Fatalf("HeatProfile() before exhaust: err = %v, want ErrNoExhaust", err)
	}
}

func TestHeatProfileAllowedAfterExhaust(t *testing.T) {
	d := newDryer(t, func() bool { return true })
	next, err := d.HeatProfile(120)
	if err != nil {
		t.Fatalf("HeatProfile() after exhaust: %v", err)
	}
	d.ApplyProfile(next)
	if !d.Heating() {
		t.Fatal("heater did not energize via profile after exhaust was established")
	}
}
