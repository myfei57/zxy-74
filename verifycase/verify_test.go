package verifycase

import (
	"testing"

	"steelpickle/internal/line"
)

func TestSpkTensionBaselineFresh(t *testing.T) {
	ln, err := line.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := ln.Tension().Recalibrate(2.0); err != nil {
		t.Fatal(err)
	}
	if got := ln.Tension().Gain(); got != 2.0 {
		t.Fatalf("gain = %v, want 2", got)
	}
	if got := ln.Strip().SagCheck(); got != 10.0 {
		t.Fatalf("sag = %v, want 10", got)
	}
}
