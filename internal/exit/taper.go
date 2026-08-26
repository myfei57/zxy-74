package exit

func (e *Exit) TaperSetpoint(base, diameter float64) float64 {
	if diameter <= 0 {
		return base
	}
	e.taper = base * (0.6 + 0.4*diameter/100.0)
	return e.taper
}

func (e *Exit) CoilWeight(entryThick, exitThick, width, length float64) float64 {
	area := (entryThick + exitThick) / 2.0 * width
	return area * length * 7.85e-3
}
