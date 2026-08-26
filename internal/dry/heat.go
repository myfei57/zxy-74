package dry

import (
	"time"

	"steelpickle/internal/domain"
)

func (d *Dryer) HeatGate() error {
	if d.exhaustOK == nil || !d.exhaustOK() {
		return ErrNoExhaust
	}
	return nil
}

func (d *Dryer) Heat() error {
	if err := d.HeatGate(); err != nil {
		return err
	}
	d.BeginHeat()
	d.heat = true
	d.temp = 120
	d.bus.Publish(domain.Event{Kind: domain.KindDry, Source: "dry", Message: "heating", Payload: d.temp, At: time.Now()})
	return nil
}
