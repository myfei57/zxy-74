package verifycase

import (
	"testing"

	"steelpickle/internal/line"
)

func TestSpkDryVentOrder(t *testing.T) {
	ln, err := line.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := ln.Dry().HeatGate(); err == nil {
		t.Fatal("heat gate opened without exhaust")
	}
	if err := ln.Exit().ExhaustEstablish(); err != nil {
		t.Fatal(err)
	}
	if err := ln.Dry().HeatGate(); err != nil {
		t.Fatalf("heat gate refused after exhaust: %v", err)
	}
	if err := ln.Dry().Heat(); err != nil {
		t.Fatalf("heat refused after exhaust: %v", err)
	}
	if err := ln.Dry().Reheat(); err != nil {
		t.Fatalf("reheat refused after exhaust: %v", err)
	}
}
