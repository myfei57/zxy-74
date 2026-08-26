package pump

import (
	"errors"
	"time"

	"steelpickle/internal/domain"
	"steelpickle/internal/event"
	"steelpickle/internal/pickle"
	"steelpickle/internal/store"
)

var (
	ErrLevelLow   = errors.New("tank level below minimum")
	ErrStripRun   = errors.New("strip still running")
	ErrNoReplenish = errors.New("concentration above replenish target")
)

type Pump struct {
	tank      *pickle.Tank
	store     *store.FileStore
	bus       *event.Bus
	stopped   func() bool
	running   bool
	startedAt time.Time
	runSec    float64
}

func New(tank *pickle.Tank, st *store.FileStore, bus *event.Bus, stopped func() bool) *Pump {
	return &Pump{tank: tank, store: st, bus: bus, stopped: stopped}
}

func (p *Pump) StartGate() error {
	if !p.tank.LevelOK() {
		return ErrLevelLow
	}
	return nil
}

func (p *Pump) Start() error {
	if err := p.StartGate(); err != nil {
		return err
	}
	p.running = true
	p.startedAt = time.Now()
	if err := p.saveState(); err != nil {
		return err
	}
	p.bus.Publish(domain.Event{Kind: domain.KindPump, Source: "pump", Message: "started", At: time.Now()})
	return nil
}

func (p *Pump) Resume() error {
	// Resume shares the same level interlock as a cold start: a pump that
	// was running before a restart must not spin up again against an
	// unconfirmed (low) tank level, or it runs dry and burns its seal.
	if err := p.StartGate(); err != nil {
		return err
	}
	p.running = true
	p.startedAt = time.Now()
	if err := p.saveState(); err != nil {
		return err
	}
	p.bus.Publish(domain.Event{Kind: domain.KindPump, Source: "pump", Message: "resumed", At: time.Now()})
	return nil
}
