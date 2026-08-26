package entry

import (
	"time"

	"steelpickle/internal/domain"
)

func (c *Controller) CoilChange() error {
	if c.coilID == "" {
		return ErrNoCoil
	}
	c.coilID = ""
	c.confirm = domain.Confirm{}
	c.headPos = 0
	c.bus.Publish(domain.Event{Kind: domain.KindCoil, Source: "entry", Message: "coil changed", At: time.Now()})
	return nil
}
