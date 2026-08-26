package tension

import (
	"steelpickle/internal/domain"
	"steelpickle/internal/store"
)

func (r *Roller) PersistedTension() (domain.TensionSnapshot, bool, error) {
	return store.LoadJSON[domain.TensionSnapshot](r.store, store.KeyTension)
}

func (r *Roller) RestoreTension(snap domain.TensionSnapshot) {
	r.setpoint = snap.Value
	r.persist = true
}
