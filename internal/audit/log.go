package audit

import (
	"steelpickle/internal/domain"
	"steelpickle/internal/event"
	"steelpickle/internal/store"
)

type Logger struct {
	store  *store.FileStore
	bus    *event.Bus
	events []domain.Event
	alarms map[string]bool
}

func New(st *store.FileStore, bus *event.Bus) *Logger {
	return &Logger{store: st, bus: bus, alarms: make(map[string]bool)}
}

func (l *Logger) Record(ev domain.Event) error {
	l.events = append(l.events, ev)
	if len(l.events) > 500 {
		l.events = append([]domain.Event(nil), l.events[len(l.events)-500:]...)
	}
	if err := store.SaveJSON(l.store, store.KeyEvents, l.events); err != nil {
		return err
	}
	return l.store.Rotate(store.KeyEvents, 500)
}

func (l *Logger) Events() []domain.Event {
	return l.events
}

func (l *Logger) Restore() error {
	events, ok, err := store.LoadJSON[[]domain.Event](l.store, store.KeyEvents)
	if err != nil {
		return err
	}
	if ok {
		l.events = events
	}
	return nil
}
