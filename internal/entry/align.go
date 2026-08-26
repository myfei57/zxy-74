package entry

import (
	"errors"
	"time"

	"steelpickle/internal/domain"
	"steelpickle/internal/event"
)

var (
	ErrNoCoil       = errors.New("no coil loaded")
	ErrInterlockHeld = errors.New("interlock latch held")
)

type Controller struct {
	bus          *event.Bus
	coilID       string
	target       float64
	confirm      domain.Confirm
	headPos      float64
	interlockOK  func() bool
	alarmSeen    bool
	samples      []float64
}

func New(bus *event.Bus) *Controller {
	c := &Controller{bus: bus, interlockOK: func() bool { return true }}
	bus.Subscribe(domain.KindAlarm, func(ev domain.Event) {
		c.alarmSeen = true
	})
	bus.Subscribe(domain.KindLatch, func(ev domain.Event) {
		c.alarmSeen = false
	})
	return c
}

func (c *Controller) SetInterlockProvider(fn func() bool) {
	if fn != nil {
		c.interlockOK = fn
	}
}

func (c *Controller) CoilLoad(id string, target float64) error {
	if id == "" {
		return ErrNoCoil
	}
	c.coilID = id
	c.target = target
	c.confirm = domain.Confirm{}
	c.headPos = 0
	c.bus.Publish(domain.Event{Kind: domain.KindCoil, Source: "entry", Message: id, Payload: target, At: time.Now()})
	return nil
}

func (c *Controller) AlignConfirm() error {
	if c.coilID == "" {
		return ErrNoCoil
	}
	c.confirm = domain.Confirm{OK: true, Position: c.target, At: time.Now()}
	c.bus.Publish(domain.Event{Kind: domain.KindAlign, Source: "entry", Message: "aligned", Payload: c.target, At: time.Now()})
	return nil
}

func (c *Controller) AlignRefresh(pos float64) {
	c.confirm = domain.Confirm{OK: true, Position: pos, At: time.Now()}
}

func (c *Controller) ConfirmState() domain.Confirm {
	return c.confirm
}

func (c *Controller) CoilID() string {
	return c.coilID
}
