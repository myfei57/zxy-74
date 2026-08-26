package tension

import (
	"errors"

	"steelpickle/internal/store"
)

var (
	ErrInvalidGain         = errors.New("gain must be positive")
	ErrTensionNotPersisted = errors.New("weld tension not persisted")
	ErrInvalidSpeed        = errors.New("target speed must be positive")
)

type Roller struct {
	store    *store.FileStore
	setpoint float64
	gain     float64
	speed    string
	persist  bool
}

func New(st *store.FileStore) *Roller {
	return &Roller{store: st, gain: 1.0, speed: "standby"}
}
