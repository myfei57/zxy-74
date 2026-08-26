package dry

import (
	"errors"
	"math"
)

var (
	ErrDewPointHigh = errors.New("dew point too high for heating")
	ErrTempRange    = errors.New("target temperature out of range")
)

func (d *Dryer) SetDewPoint(dew float64) {
	d.dew = dew
}

func (d *Dryer) DewPoint() float64 {
	return d.dew
}

func (d *Dryer) DewGuard() error {
	if d.dew > 40 {
		return ErrDewPointHigh
	}
	return nil
}

func (d *Dryer) HeatProfile(target float64) (float64, error) {
	if err := d.HeatGate(); err != nil {
		return 0, err
	}
	if err := d.DewGuard(); err != nil {
		return 0, err
	}
	if target < 60 || target > 180 {
		return 0, ErrTempRange
	}
	step := math.Min(target, d.temp+15)
	return step, nil
}

func (d *Dryer) ApplyProfile(next float64) {
	d.temp = next
	d.heat = true
}
