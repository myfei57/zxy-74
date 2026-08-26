package verifycase

import (
	"testing"

	"steelpickle/internal/line"
)

func TestSpkAcidPumpLevelOrder(t *testing.T) {
	ln, err := line.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := ln.Pickle().LevelCheck(1.0); err != nil {
		t.Fatal(err)
	}
	if err := ln.Pump().Start(); err == nil {
		t.Fatal("pump started with low level")
	}
	if err := ln.Pickle().LevelCheck(4.0); err != nil {
		t.Fatal(err)
	}
	if err := ln.Pump().Start(); err != nil {
		t.Fatalf("pump refused with adequate level: %v", err)
	}
	if err := ln.Pickle().LevelCheck(0.8); err != nil {
		t.Fatal(err)
	}
	if err := ln.Pump().Resume(); err == nil {
		t.Fatal("resume started pump with low level")
	}
}
