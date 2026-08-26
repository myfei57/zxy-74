package pickle

import (
	"time"

	"steelpickle/internal/domain"
	"steelpickle/internal/store"
)

func (t *Tank) Calibrate(offset float64) error {
	t.offset = offset
	return store.SaveJSON(t.store, store.KeyAcid, domain.AcidSnapshot{Level: t.level, Offset: offset, Saved: time.Now()})
}

func (t *Tank) Offset() float64 {
	return t.offset
}

func (t *Tank) Concentration() float64 {
	return t.level + t.offset
}

func (t *Tank) RestoreAcid(snap domain.AcidSnapshot) {
	t.level = snap.Level
	t.offset = snap.Offset
}
