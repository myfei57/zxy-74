package exit

import (
	"errors"
	"time"

	"steelpickle/internal/domain"
	"steelpickle/internal/event"
	"steelpickle/internal/pickle"
	"steelpickle/internal/store"
	"steelpickle/internal/strip"
)

var (
	ErrRinseActive = errors.New("rinse still active")
	ErrTrackStale  = errors.New("weld track stale")
)

type Exit struct {
	tank     *pickle.Tank
	strip    *strip.Strip
	store    *store.FileStore
	bus      *event.Bus
	exhaust  bool
	rollUp   bool
	shearPos float64
	taper    float64
	shearOff float64
	reportOK bool
}

func New(tank *pickle.Tank, st *strip.Strip, store *store.FileStore, bus *event.Bus) *Exit {
	return &Exit{tank: tank, strip: st, store: store, bus: bus, reportOK: true}
}

func (e *Exit) ExhaustEstablish() error {
	e.exhaust = true
	e.bus.Publish(domain.Event{Kind: domain.KindExhaust, Source: "exit", Message: "established", At: time.Now()})
	return nil
}

func (e *Exit) ExhaustOK() bool {
	return e.reportOK
}

func (e *Exit) Taper() float64 {
	return e.taper
}

func (e *Exit) SetShearOffset(offset float64) {
	e.shearOff = offset
}

func (e *Exit) ShearOffset() float64 {
	return e.shearOff
}
