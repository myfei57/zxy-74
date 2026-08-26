package dry

import (
	"errors"
	"time"

	"steelpickle/internal/event"
	"steelpickle/internal/store"
)

var ErrNoExhaust = errors.New("exhaust not established")

type Dryer struct {
	exhaustOK  func() bool
	store      *store.FileStore
	bus        *event.Bus
	heat       bool
	temp       float64
	dew        float64
	startedAt  time.Time
	heatCycles int
	heatArmed  bool
}

func New(exhaustOK func() bool, st *store.FileStore, bus *event.Bus) *Dryer {
	return &Dryer{exhaustOK: exhaustOK, store: st, bus: bus, dew: -20, heatArmed: true}
}

func (d *Dryer) Heating() bool {
	return d.heat
}

func (d *Dryer) Temp() float64 {
	return d.temp
}
