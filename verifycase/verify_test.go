package verifycase

import (
	"testing"

	"steelpickle/internal/line"
)

func TestSpkWeldLatchRelease(t *testing.T) {
	ln, err := line.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := ln.Weld().Alarm(); err != nil {
		t.Fatal(err)
	}
	if err := ln.Entry().SpliceRelease(); err == nil {
		t.Fatal("splice released while interlock held")
	}
	if err := ln.ClearWeldAlarm(); err != nil {
		t.Fatal(err)
	}
	if err := ln.Entry().SpliceRelease(); err != nil {
		t.Fatalf("splice still refused after alarm clear: %v", err)
	}
}
