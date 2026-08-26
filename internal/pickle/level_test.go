package pickle

import (
	"sync/atomic"
	"testing"

	"steelpickle/internal/domain"
	"steelpickle/internal/event"
	"steelpickle/internal/store"
)

func newTank(t *testing.T) (*Tank, *event.Bus, *int32, *int32) {
	t.Helper()
	st, err := store.NewFileStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bus := event.NewBus()
	low, clear := new(int32), new(int32)
	bus.Subscribe(domain.KindLevel, func(ev domain.Event) {
		if ev.Message == "level-low" {
			atomic.AddInt32(low, 1)
		}
		if ev.Message == "level-low-clear" {
			atomic.AddInt32(clear, 1)
		}
	})
	return New(st, bus), bus, low, clear
}

// Sampling below the minimum drops the level interlock and reports a
// level-low event. This is the interlock the operator saw trip while the
// pump nonetheless spun up; the visible audit alarm is raised by the line
// layer, which holds the audit logger.
func TestLevelCheckBelowMinimumReportsLow(t *testing.T) {
	tank, _, low, _ := newTank(t)
	if err := tank.LevelCheck(1.0); err != nil {
		t.Fatal(err)
	}
	if tank.LevelOK() {
		t.Fatalf("LevelOK = true, want false below minimum")
	}
	if got := atomic.LoadInt32(low); got != 1 {
		t.Fatalf("level-low report = %d, want 1", got)
	}
}

// Sampling back above the minimum lifts the interlock and reports the
// all-clear.
func TestLevelCheckRecoveryReportsClear(t *testing.T) {
	tank, _, low, clear := newTank(t)
	if err := tank.LevelCheck(1.0); err != nil {
		t.Fatal(err)
	}
	if err := tank.LevelCheck(3.0); err != nil { // above minLevel 2.5
		t.Fatal(err)
	}
	if !tank.LevelOK() {
		t.Fatalf("LevelOK = false, want true above minimum")
	}
	if got := atomic.LoadInt32(low); got != 1 {
		t.Fatalf("level-low report = %d, want 1 (no re-report on recovery)", got)
	}
	if got := atomic.LoadInt32(clear); got != 1 {
		t.Fatalf("level-low-clear report = %d, want 1", got)
	}
}

// Repeated low samples do not re-report low each time; the report is an
// edge, not a level.
func TestLevelLowReportIsEdgeNotLevel(t *testing.T) {
	tank, _, low, _ := newTank(t)
	if err := tank.LevelCheck(1.0); err != nil {
		t.Fatal(err)
	}
	if err := tank.LevelCheck(1.0); err != nil {
		t.Fatal(err)
	}
	if err := tank.LevelCheck(0.5); err != nil {
		t.Fatal(err)
	}
	if got := atomic.LoadInt32(low); got != 1 {
		t.Fatalf("level-low report = %d, want 1 (edge, not level)", got)
	}
}
