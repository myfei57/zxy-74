package tension

import (
	"steelpickle/internal/domain"
	"steelpickle/internal/store"
)

func (r *Roller) AllowSpeedup() error {
	snap, ok, err := store.LoadJSON[domain.TensionSnapshot](r.store, store.KeyTension)
	if err != nil {
		return err
	}
	if !ok {
		return ErrTensionNotPersisted
	}
	r.setpoint = snap.Value
	r.speed = "running"
	r.persist = true
	return nil
}

func (r *Roller) SpeedPermitted() bool {
	return r.persist
}
