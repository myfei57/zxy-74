package exit

import (
	"time"

	"steelpickle/internal/domain"
)

func (e *Exit) Shear() error {
	if !e.strip.ShearPermit() {
		return ErrTrackStale
	}
	e.shearPos = e.strip.TrackPosition() + e.shearOff
	e.bus.Publish(domain.Event{Kind: domain.KindShear, Source: "exit", Message: "sheared", Payload: e.shearPos, At: time.Now()})
	return nil
}

func (e *Exit) LastShear() float64 {
	return e.shearPos
}
