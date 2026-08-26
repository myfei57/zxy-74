package weld

import (
	"time"

	"steelpickle/internal/domain"
	"steelpickle/internal/store"
)

func (w *Welder) PersistTension(value float64) error {
	w.tension = value
	snap := domain.TensionSnapshot{Value: value, Saved: time.Now()}
	if err := store.SaveJSON(w.store, store.KeyTension, snap); err != nil {
		return err
	}
	w.bus.Publish(domain.Event{Kind: domain.KindTension, Source: "weld", Message: "persisted", Payload: value, At: time.Now()})
	return nil
}

func (w *Welder) Tension() float64 {
	return w.tension
}

func (w *Welder) RestoreTension(snap domain.TensionSnapshot) {
	w.tension = snap.Value
}
