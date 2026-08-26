package pump

func (p *Pump) ReplenishGate(minConcentration float64) error {
	conc := p.tank.Level() + p.tank.Offset()
	if conc >= minConcentration {
		return ErrNoReplenish
	}
	return nil
}
