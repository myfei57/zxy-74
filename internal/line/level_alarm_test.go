package line

import (
	"slices"
	"testing"

	"steelpickle/internal/pickle"
)

// StartAcidLoop against a low level must refuse to start the pump and must
// raise the tank-level-low alarm. This is the headline failure: the alarm
// had fired and the pump still spun up.
func TestStartAcidLoopBlockedByLowLevelRaisesAlarm(t *testing.T) {
	ln, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := ln.StartAcidLoop(1.0); err == nil {
		t.Fatalf("StartAcidLoop with low level should error")
	}
	if ln.Pump().Running() {
		t.Fatalf("pump must not start against a low level")
	}
	if !slices.Contains(ln.Audit().ActiveAlarms(), pickle.AlarmLevelLow) {
		t.Fatalf("tank-level-low alarm should be raised")
	}
}

// After the level recovers above the minimum, StartAcidLoop proceeds and
// the level-low alarm is cleared.
func TestStartAcidLoopProceedsAfterLevelRecovery(t *testing.T) {
	ln, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := ln.StartAcidLoop(1.0); err == nil {
		t.Fatalf("first start with low level should error")
	}
	if err := ln.StartAcidLoop(4.0); err != nil {
		t.Fatalf("start after recovery = %v", err)
	}
	if !ln.Pump().Running() {
		t.Fatalf("pump should run after a clean start")
	}
	if slices.Contains(ln.Audit().ActiveAlarms(), pickle.AlarmLevelLow) {
		t.Fatalf("tank-level-low alarm should be cleared after recovery")
	}
}

// ResumeAcidLoop (the restart path) must be blocked by a low level too.
func TestResumeAcidLoopBlockedByLowLevel(t *testing.T) {
	ln, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := ln.ResumeAcidLoop(1.0); err == nil {
		t.Fatalf("ResumeAcidLoop with low level should error")
	}
	if ln.Pump().Running() {
		t.Fatalf("pump must not resume against a low level")
	}
	if !slices.Contains(ln.Audit().ActiveAlarms(), pickle.AlarmLevelLow) {
		t.Fatalf("tank-level-low alarm should be raised")
	}
}
