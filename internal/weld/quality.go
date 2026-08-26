package weld

import "errors"

var ErrPowerInvalid = errors.New("weld power invalid")

func (w *Welder) SetPower(voltage, current float64) error {
	if voltage <= 0 || current <= 0 {
		return ErrPowerInvalid
	}
	w.voltage = voltage
	w.current = current
	return nil
}

func (w *Welder) SetLineSpeed(speed float64) {
	w.lineSpeed = speed
}

func (w *Welder) HeatInput() float64 {
	if w.lineSpeed <= 0 {
		return 0
	}
	return w.voltage * w.current / w.lineSpeed
}

func (w *Welder) PowerState() (float64, float64) {
	return w.voltage, w.current
}
