package tension

import (
	"math"

	"steelpickle/internal/store"
)

func (r *Roller) Recalibrate(gain float64) error {
	if gain <= 0 {
		return ErrInvalidGain
	}
	if math.Abs(gain-r.gain) < 0.05 {
		return nil
	}
	r.gain = gain
	return store.SaveJSON(r.store, store.KeyGain, gain)
}

func (r *Roller) Gain() float64 {
	return r.gain
}
