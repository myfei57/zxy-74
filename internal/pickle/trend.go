package pickle

func (t *Tank) PushLevel(value float64) {
	t.trend = append(t.trend, value)
	if len(t.trend) > 8 {
		t.trend = append([]float64(nil), t.trend[len(t.trend)-8:]...)
	}
}

func (t *Tank) LevelTrend() float64 {
	if len(t.trend) < 2 {
		return 0
	}
	half := len(t.trend) / 2
	recent := t.trend[half:]
	older := t.trend[:half]
	return avg(recent) - avg(older)
}

func avg(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	total := 0.0
	for _, value := range values {
		total += value
	}
	return total / float64(len(values))
}
