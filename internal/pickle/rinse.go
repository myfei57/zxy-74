package pickle

import (
	"time"

	"steelpickle/internal/domain"
	"steelpickle/internal/store"
)

func (t *Tank) Rinse() error {
	t.valve = true
	t.flush = false
	if err := t.saveRinse(); err != nil {
		return err
	}
	t.bus.Publish(domain.Event{Kind: domain.KindRinse, Source: "pickle", Message: "rinsing", At: time.Now()})
	return nil
}

func (t *Tank) RinseFlush() error {
	t.flush = true
	t.bus.Publish(domain.Event{Kind: domain.KindRinse, Source: "pickle", Message: "flushed", At: time.Now()})
	return nil
}

func (t *Tank) RinseStop() error {
	t.valve = false
	if err := t.saveRinse(); err != nil {
		return err
	}
	t.bus.Publish(domain.Event{Kind: domain.KindRinse, Source: "pickle", Message: "stopped", At: time.Now()})
	return nil
}

func (t *Tank) Rinsing() bool {
	return t.reportActive
}

func (t *Tank) Flushed() bool {
	return t.flush
}

func (t *Tank) RestoreRinse(active bool) {
	t.valve = active
}

func (t *Tank) RinsePersisted() (domain.RinseSnapshot, bool, error) {
	return store.LoadJSON[domain.RinseSnapshot](t.store, store.KeyRinse)
}

func (t *Tank) saveRinse() error {
	return store.SaveJSON(t.store, store.KeyRinse, domain.RinseSnapshot{Active: t.valve, Saved: time.Now()})
}
