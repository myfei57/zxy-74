package verifycase

import (
	"testing"

	"steelpickle/internal/line"
)

func TestSpkStopOrder(t *testing.T) {
	ln, err := line.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := ln.Pump().Stop(); err == nil {
		t.Fatal("pump stopped while strip running")
	}
	if err := ln.Strip().Stop(); err != nil {
		t.Fatal(err)
	}
	if err := ln.Strip().TailRinse(); err == nil {
		t.Fatal("tail marked clean without flush")
	}
	if err := ln.Pump().Stop(); err != nil {
		t.Fatalf("pump refused after strip stopped: %v", err)
	}
}
