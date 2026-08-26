package pump

import (
	"time"

	"steelpickle/internal/store"
)

func (p *Pump) StartedAt() time.Time {
	return p.startedAt
}

func (p *Pump) RecordRun(seconds float64) error {
	p.runSec += seconds
	return store.SaveJSON(p.store, store.KeyHours, p.runSec)
}

func (p *Pump) RunSeconds() float64 {
	return p.runSec
}

func (p *Pump) RestoreRun(seconds float64) {
	p.runSec = seconds
}
