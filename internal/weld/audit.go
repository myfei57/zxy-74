package weld

import (
	"steelpickle/internal/domain"
	"steelpickle/internal/store"
)

func (w *Welder) State() string {
	return w.state
}

func (w *Welder) LastWeld() (domain.WeldRecord, bool, error) {
	return store.LoadJSON[domain.WeldRecord](w.store, store.KeyWeld)
}
