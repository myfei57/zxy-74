package pickle

import (
	"time"

	"steelpickle/internal/domain"
	"steelpickle/internal/event"
	"steelpickle/internal/store"
)

type Tank struct {
	store   *store.FileStore
	bus     *event.Bus
	level   float64
	minLevel float64
	offset  float64
	valve   bool
	flush   bool
	trend   []float64
	reportActive bool
}

func New(st *store.FileStore, bus *event.Bus) *Tank {
	return &Tank{store: st, bus: bus, minLevel: 2.5, reportActive: false}
}

func (t *Tank) LevelCheck(sample float64) error {
	t.level = sample
	t.PushLevel(sample)
	t.bus.Publish(domain.Event{Kind: domain.KindLevel, Source: "pickle", Message: "sampled", Payload: sample, At: time.Now()})
	return nil
}

func (t *Tank) LevelOK() bool {
	return t.level >= t.minLevel
}

func (t *Tank) Level() float64 {
	return t.level
}
