package audit

import (
	"testing"
	"time"

	"steelpickle/internal/domain"
	"steelpickle/internal/event"
	"steelpickle/internal/store"
)

func TestRecordAndRestore(t *testing.T) {
	st, err := store.NewFileStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	logger := New(st, event.NewBus())
	ev := domain.Event{Kind: domain.KindCoil, Source: "test", Message: "c1", At: time.Now()}
	if err := logger.Record(ev); err != nil {
		t.Fatal(err)
	}
	restored := New(st, event.NewBus())
	if err := restored.Restore(); err != nil {
		t.Fatal(err)
	}
	if len(restored.Events()) != 1 || restored.Events()[0].Message != "c1" {
		t.Fatalf("events = %+v", restored.Events())
	}
}

func TestAlarmLifecycle(t *testing.T) {
	st, err := store.NewFileStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	logger := New(st, event.NewBus())
	logger.RaiseAlarm("demo")
	if len(logger.ActiveAlarms()) != 1 {
		t.Fatalf("alarms = %v", logger.ActiveAlarms())
	}
	logger.ClearAlarm("demo")
	if len(logger.ActiveAlarms()) != 0 {
		t.Fatalf("alarms = %v", logger.ActiveAlarms())
	}
}

func TestHandleIsUnique(t *testing.T) {
	st, err := store.NewFileStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	logger := New(st, event.NewBus())
	a := logger.NewHandle()
	b := logger.NewHandle()
	if a == b {
		t.Fatal("handles must be unique")
	}
}
