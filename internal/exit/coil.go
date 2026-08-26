package exit

import (
	"time"

	"steelpickle/internal/domain"
)

func (e *Exit) CoilChange() error {
	if err := e.tank.RinseStop(); err != nil {
		return err
	}
	if err := e.SqueezeRollLift(); err != nil {
		return err
	}
	if err := e.Shear(); err != nil {
		return err
	}
	e.bus.Publish(domain.Event{Kind: domain.KindCoil, Source: "exit", Message: "changed", At: time.Now()})
	return nil
}
