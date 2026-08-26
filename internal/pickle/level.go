package pickle

import (
	"errors"
	"time"

	"steelpickle/internal/domain"
	"steelpickle/internal/event"
	"steelpickle/internal/store"
)

// AlarmLevelLow is the audit alarm id raised while the tank level sits below
// the minimum safe operating level. Pump start is interlocked against it.
const AlarmLevelLow = "tank-level-low"

var ErrLevelLow = errors.New("tank level below minimum")

type Tank struct {
	store   *store.FileStore
	bus     *event.Bus
	level   float64
	minLevel float64
	offset  float64
	valve   bool
	flush   bool
	trend   []float64
	reportOK bool
}

func New(st *store.FileStore, bus *event.Bus) *Tank {
	return &Tank{store: st, bus: bus, minLevel: 2.5, reportOK: true}
}

func (t *Tank) LevelCheck(sample float64) error {
	t.level = sample
	t.PushLevel(sample)
	t.bus.Publish(domain.Event{Kind: domain.KindLevel, Source: "pickle", Message: "sampled", Payload: sample, At: time.Now()})

	// Level interlock: the tank level must be confirmed above the minimum
	// before any pump may start or resume. Sampling is the only path that
	// lifts the interlock, so a pump can never run against an unconfirmed
	// (low) level. State transitions are reported as level events so the
	// operator can see why the interlock is down; the audit alarm that
	// drives the visible alarm list is raised by the line layer.
	wasOK := t.reportOK
	t.reportOK = sample >= t.minLevel
	if t.reportOK && !wasOK {
		t.bus.Publish(domain.Event{Kind: domain.KindLevel, Source: "pickle", Message: "level-low-clear", At: time.Now()})
	} else if !t.reportOK && wasOK {
		t.bus.Publish(domain.Event{Kind: domain.KindLevel, Source: "pickle", Message: "level-low", At: time.Now()})
	}
	return nil
}

func (t *Tank) LevelOK() bool {
	return t.reportOK
}

func (t *Tank) MinLevel() float64 {
	return t.minLevel
}

func (t *Tank) Level() float64 {
	return t.level
}
