package dry

func (d *Dryer) Reheat() error {
	if err := d.HeatGate(); err != nil {
		return err
	}
	d.BeginHeat()
	d.heat = true
	d.temp = 120
	return nil
}
