package exit

// squeezeRinseOK reports whether the rinse spray has stopped, which is the
// precondition for lifting the squeeze roll. Lifting the roll while the spray
// is still running lets the strip carry acid into the dryer and corrodes the
// furnace entry, so the guard must track the real valve state, not a stale flag.
func (e *Exit) squeezeRinseOK() bool {
	return !e.tank.Rinsing()
}

func (e *Exit) SqueezeRollLift() error {
	if !e.squeezeRinseOK() {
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
	if !e.squeezeRinseOK() {
		return ErrRinseActive
	}
	e.rollUp = true
	return nil
}

func (e *Exit) RollUp() bool {
	return e.rollUp
}
