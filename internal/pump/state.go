package pump

import (
	"time"

	"steelpickle/internal/domain"
	"steelpickle/internal/store"
)

func (p *Pump) Running() bool {
	return p.running
}

func (p *Pump) Restore(snap domain.PumpSnapshot) {
	p.running = snap.Running
}

func (p *Pump) Persisted() (domain.PumpSnapshot, bool, error) {
	return store.LoadJSON[domain.PumpSnapshot](p.store, store.KeyPump)
}

func (p *Pump) saveState() error {
	return store.SaveJSON(p.store, store.KeyPump, domain.PumpSnapshot{Running: p.running, Saved: time.Now()})
}
