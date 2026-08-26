package pump

import (
	"time"

	"steelpickle/internal/domain"
)

func (p *Pump) StopGate() error {
	if !p.localStopOK {
		return ErrStripRun
	}
	return nil
}

func (p *Pump) Stop() error {
	if err := p.StopGate(); err != nil {
		return err
	}
	p.running = false
	if !p.startedAt.IsZero() {
		_ = p.RecordRun(time.Since(p.startedAt).Seconds())
	}
	p.startedAt = time.Time{}
	if err := p.saveState(); err != nil {
		return err
	}
	p.bus.Publish(domain.Event{Kind: domain.KindPump, Source: "pump", Message: "stopped", At: time.Now()})
	return nil
}
