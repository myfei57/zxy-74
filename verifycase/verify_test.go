package verifycase

import (
	"testing"

	"steelpickle/internal/line"
)

func TestSpkSqueezeRollOrder(t *testing.T) {
	ln, err := line.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := ln.Pickle().Rinse(); err != nil {
		t.Fatal(err)
	}
	if err := ln.Exit().SqueezeRollLift(); err == nil {
		t.Fatal("rolls lifted while rinse active")
	}
	if err := ln.Pickle().RinseStop(); err != nil {
		t.Fatal(err)
	}
	if err := ln.Exit().SqueezeRollLift(); err != nil {
		t.Fatalf("roll lift refused after rinse stopped: %v", err)
	}
}
