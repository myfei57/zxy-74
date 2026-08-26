package weld

import (
	"steelpickle/internal/domain"
	"steelpickle/internal/event"
	"steelpickle/internal/store"
)

type Welder struct {
	align     func() domain.Confirm
	store     *store.FileStore
	bus       *event.Bus
	gate      domain.Confirm
	state     string
	track     float64
	seamID    string
	tension   float64
	latch     bool
	alarm     bool
	voltage   float64
	current   float64
	lineSpeed float64
	baseTrack float64
}

func New(align func() domain.Confirm, st *store.FileStore, bus *event.Bus) *Welder {
	return &Welder{align: align, store: st, bus: bus, state: "idle"}
}
