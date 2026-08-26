package tension

func (r *Roller) ApplySetpoint(value float64) {
	r.setpoint = value
}

func (r *Roller) Setpoint() float64 {
	return r.setpoint
}

func (r *Roller) Speed() string {
	return r.speed
}
