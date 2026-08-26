package verifycase

import (
	"testing"

	"steelpickle/internal/line"
)

func TestSpkAcidConcBaselineFresh(t *testing.T) {
	ln, err := line.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := ln.Pickle().LevelCheck(2.0); err != nil {
		t.Fatal(err)
	}
	if err := ln.Pickle().Calibrate(-0.5); err != nil {
		t.Fatal(err)
	}
	if got := ln.Pickle().Offset(); got != -0.5 {
		t.Fatalf("offset = %v, want -0.5", got)
	}
	if err := ln.Pump().ReplenishGate(2.0); err != nil {
		t.Fatalf("replenish refused while concentration below target: %v", err)
	}
}
