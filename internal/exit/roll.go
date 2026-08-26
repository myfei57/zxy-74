package exit

func (e *Exit) SqueezeRollLift() error {
	if e.tank.Rinsing() {
		return ErrRinseActive
	}
	e.rollUp = true
	return nil
}

func (e *Exit) SqueezeRollDown() error {
	e.rollUp = false
	return nil
}

func (e *Exit) RecoverLift() error {
	if e.tank.Rinsing() {
		return ErrRinseActive
	}
	e.rollUp = true
	return nil
}

func (e *Exit) RollUp() bool {
	return e.rollUp
}
