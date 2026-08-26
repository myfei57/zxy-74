package weld

import (
	"errors"
	"time"

	"steelpickle/internal/domain"
)

var (
	ErrAlignPending = errors.New("alignment not confirmed")
	ErrArcBlocked   = errors.New("arc gate closed")
	ErrLatchHeld    = errors.New("interlock latch held")
)

func (w *Welder) GateArc() error {
	confirm := w.align()
	if !confirm.OK {
		return ErrAlignPending
	}
	w.gate = confirm
	return nil
}

func (w *Welder) Arc() error {
	if !w.gate.OK {
		return ErrArcBlocked
	}
	if w.latch {
		return ErrLatchHeld
	}
	w.state = "welding"
	w.track = w.gate.Position
	w.bus.Publish(domain.Event{Kind: domain.KindArc, Source: "weld", Message: "arc struck", Payload: w.track, At: time.Now()})
	return nil
}

func (w *Welder) ArcPostSplice() error {
	if err := w.GateArc(); err != nil {
		return err
	}
	return w.Arc()
}
