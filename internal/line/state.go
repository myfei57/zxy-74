package line

func (l *Line) State() map[string]any {
	confirm := l.Entry().ConfirmState()
	rinsePersisted, _, _ := l.Pickle().RinsePersisted()
	voltage, current := l.Weld().PowerState()
	return map[string]any{
		"phase":    l.phase,
		"coilNo":   l.coilNo,
		"handle":   l.handle,
		"coil":     l.Entry().CoilID(),
		"head":     l.Entry().HeadPosition(),
		"aligned":  confirm.OK,
		"position": confirm.Position,
		"centerError": l.Entry().CenterError(),
		"correction":  l.Entry().Correction(),
		"sampleCount": l.Entry().SampleCount(),
		"sampleAvg":   l.Entry().MovingAverage(),
		"sampleSettle": l.Entry().SampleSettle(),
		"weld": map[string]any{
			"state":     l.Weld().State(),
			"track":     l.Weld().TrackPoint(),
			"seam":      l.Weld().SeamID(),
			"alarm":     l.Weld().AlarmActive(),
			"interlock": l.Weld().InterlockOK(),
			"tension":   l.Weld().Tension(),
			"heatInput": l.Weld().HeatInput(),
			"voltage":   voltage,
			"current":   current,
		},
		"tension": map[string]any{
			"setpoint": l.Tension().Setpoint(),
			"gain":     l.Tension().Gain(),
			"speed":    l.Tension().Speed(),
			"allowed":  l.Tension().SpeedPermitted(),
		},
		"pickle": map[string]any{
			"level":          l.Pickle().Level(),
			"rinsing":        l.Pickle().Rinsing(),
			"offset":         l.Pickle().Offset(),
			"flushed":        l.Pickle().Flushed(),
			"trend":          l.Pickle().LevelTrend(),
			"rinsingPersist": rinsePersisted.Active,
		},
		"pump": map[string]any{
			"running": l.Pump().Running(),
			"runSec":  l.Pump().RunSeconds(),
		},
		"dry": map[string]any{
			"heating": l.Dry().Heating(),
			"temp":    l.Dry().Temp(),
			"dew":     l.Dry().DewPoint(),
			"cycles":  l.Dry().HeatCycles(),
			"session": l.Dry().SessionSeconds(),
		},
		"exit": map[string]any{
			"exhaust":    l.Exit().ExhaustOK(),
			"rollUp":     l.Exit().RollUp(),
			"shear":      l.Exit().LastShear(),
			"taper":      l.Exit().Taper(),
			"shearOffset": l.Exit().ShearOffset(),
		},
		"strip": map[string]any{
			"running":   l.Strip().Running(),
			"track":     l.Strip().TrackPosition(),
			"seam":      l.Strip().SeamID(),
			"tailDirty": l.Strip().TailDirty(),
			"speed":     l.Strip().Speed(),
			"travel":    l.Strip().Travel(),
		},
		"alarms": l.audit.ActiveAlarms(),
	}
}
