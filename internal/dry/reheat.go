package dry

func (d *Dryer) Reheat() error {
	d.BeginHeat()
	d.heat = true
	d.temp = 120
	return nil
}
