package dry

import "time"

func (d *Dryer) BeginHeat() {
	d.startedAt = time.Now()
	d.heatCycles++
}

func (d *Dryer) SessionSeconds() float64 {
	if d.startedAt.IsZero() {
		return 0
	}
	return time.Since(d.startedAt).Seconds()
}

func (d *Dryer) HeatCycles() int {
	return d.heatCycles
}
