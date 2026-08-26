package weld

import (
	"time"

	"github.com/google/uuid"

	"steelpickle/internal/domain"
	"steelpickle/internal/store"
)

func (w *Welder) Splice() error {
	if w.state != "welding" {
		return ErrArcBlocked
	}
	w.seamID = uuid.NewString()
	rec := domain.WeldRecord{SeamID: w.seamID, Position: w.baseTrack, Tension: w.tension, HeatInput: w.HeatInput(), At: time.Now()}
	if err := store.SaveJSON(w.store, store.KeyWeld, rec); err != nil {
		return err
	}
	if err := store.SaveJSON(w.store, store.SeamPrefix+w.seamID, rec); err != nil {
		return err
	}
	w.state = "spliced"
	w.bus.Publish(domain.Event{Kind: domain.KindWeld, Source: "weld", Message: w.seamID, Payload: w.track, At: time.Now()})
	return nil
}

func (w *Welder) TrackPoint() float64 {
	return w.track
}

func (w *Welder) SeamID() string {
	return w.seamID
}
