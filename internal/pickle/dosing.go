package pickle

import "errors"

var ErrTankVolume = errors.New("tank volume must be positive")

type DosePlan struct {
	Required bool
	Dose     float64
	Current  float64
	Target   float64
}

func (t *Tank) DoseVolume(volume, target float64) (float64, error) {
	if volume <= 0 {
		return 0, ErrTankVolume
	}
	shortfall := target - t.Concentration()
	if shortfall <= 0 {
		return 0, nil
	}
	return shortfall * volume, nil
}

func (t *Tank) PlanDose(volume, target float64) (DosePlan, error) {
	dose, err := t.DoseVolume(volume, target)
	if err != nil {
		return DosePlan{}, err
	}
	return DosePlan{Required: dose > 0, Dose: dose, Current: t.Concentration(), Target: target}, nil
}

func (t *Tank) ApplyDose(dose, volume float64) {
	if volume > 0 {
		t.level += dose / volume
	}
}
