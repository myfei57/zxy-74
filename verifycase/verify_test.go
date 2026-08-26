package verifycase

import (
	"testing"

	"steelpickle/internal/line"
)

func TestSpkWeldTrackFresh(t *testing.T) {
	ln, err := line.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := ln.LoadCoil("c1", 100); err != nil {
		t.Fatal(err)
	}
	if err := ln.Entry().AlignConfirm(); err != nil {
		t.Fatal(err)
	}
	if err := ln.WeldAndSpeedup(); err != nil {
		t.Fatal(err)
	}
	if got := ln.Strip().TrackPosition(); got != 100 {
		t.Fatalf("track = %v, want 100", got)
	}
	if err := ln.SpliceAndRefresh(150); err != nil {
		t.Fatalf("splice refresh: %v", err)
	}
	if got := ln.Strip().TrackPosition(); got != 150 {
		t.Fatalf("track after splice = %v, want 150", got)
	}
	if err := ln.Exit().Shear(); err != nil {
		t.Fatalf("shear refused after fresh track: %v", err)
	}
	if got := ln.Exit().LastShear(); got != 150 {
		t.Fatalf("shear position = %v, want 150", got)
	}
}
