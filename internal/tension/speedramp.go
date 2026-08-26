package tension

import (
	"errors"

	"steelpickle/internal/domain"
	"steelpickle/internal/store"
)

var ErrRampUnready = errors.New("tension not ready for ramp")

type SpeedStep struct {
	Speed     float64
	Setpoint  float64
	StepIndex int
}

type RampPlan struct {
	Steps  []SpeedStep
	Target float64
}

func (r *Roller) PlanSpeedup(target float64) (RampPlan, error) {
	if target <= 0 {
		return RampPlan{}, ErrInvalidSpeed
	}
	snap, ok, err := store.LoadJSON[domain.TensionSnapshot](r.store, store.KeyTension)
	if err != nil {
		return RampPlan{}, err
	}
	if !ok || !r.persist {
		return RampPlan{}, ErrRampUnready
	}
	count := 3
	if target > 2.0 {
		count = 5
	}
	stepSize := target / float64(count)
	steps := make([]SpeedStep, 0, count)
	for i := 1; i <= count; i++ {
		steps = append(steps, SpeedStep{
			Speed:     stepSize * float64(i),
			Setpoint:  snap.Value,
			StepIndex: i,
		})
	}
	r.speed = "ramping"
	return RampPlan{Steps: steps, Target: target}, nil
}

func (r *Roller) ApplyStep(step SpeedStep) error {
	if !r.persist {
		return ErrRampUnready
	}
	r.setpoint = step.Setpoint
	r.speed = "running"
	if step.StepIndex >= 5 || step.Speed >= r.setpoint+0.01 {
		r.speed = "full"
	}
	return nil
}
