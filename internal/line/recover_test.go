package line

import (
	"slices"
	"testing"

	"steelpickle/internal/domain"
	"steelpickle/internal/pickle"
	"steelpickle/internal/store"
)

func hasAlarm(ln *Line, id string) bool {
	return slices.Contains(ln.Audit().ActiveAlarms(), id)
}

// Recover must not bring a pump back to a running state when the restored
// acid level is below the minimum. This is the restart-after-crash path:
// the snapshot says the pump was running, but the level is unconfirmed, so
// the pump stays stopped rather than spinning up dry. The level-low alarm
// is also raised so the operator can see why.
func TestRecoverForcesPumpStoppedOnLowLevel(t *testing.T) {
	ln, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	st := ln.store

	// Persist a snapshot as if a crash happened mid-acid-loop: pump running,
	// but the tank level recorded low (below the 2.5 minimum).
	if err := store.SaveJSON(st, store.KeyAcid, domain.AcidSnapshot{Level: 1.0}); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveJSON(st, store.KeyPump, domain.PumpSnapshot{Running: true}); err != nil {
		t.Fatal(err)
	}

	if err := ln.Recover(); err != nil {
		t.Fatalf("Recover = %v", err)
	}
	if ln.Pump().Running() {
		t.Fatalf("pump must not be running after recover with a low level")
	}
	if ln.Pickle().LevelOK() {
		t.Fatalf("level interlock must be down for a low restored level")
	}
	if !hasAlarm(ln, pickle.AlarmLevelLow) {
		t.Fatalf("tank-level-low alarm must be raised for a low restored level")
	}
}

// Conversely, when the restored level is above the minimum, recover may
// restore the pump's running state without forcing a stop, and no
// level-low alarm is raised.
func TestRecoverKeepsPumpRunningOnConfirmedLevel(t *testing.T) {
	ln, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	st := ln.store

	if err := store.SaveJSON(st, store.KeyAcid, domain.AcidSnapshot{Level: 4.0}); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveJSON(st, store.KeyPump, domain.PumpSnapshot{Running: true}); err != nil {
		t.Fatal(err)
	}

	if err := ln.Recover(); err != nil {
		t.Fatalf("Recover = %v", err)
	}
	if !ln.Pump().Running() {
		t.Fatalf("pump should remain running after recover with a good level")
	}
	if !ln.Pickle().LevelOK() {
		t.Fatalf("level interlock should be up for a good restored level")
	}
	if hasAlarm(ln, pickle.AlarmLevelLow) {
		t.Fatalf("no tank-level-low alarm for a good restored level")
	}
}

