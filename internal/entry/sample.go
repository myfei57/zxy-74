package entry

func (c *Controller) PushSample(value float64) {
	c.samples = append(c.samples, value)
	if len(c.samples) > 12 {
		c.samples = append([]float64(nil), c.samples[len(c.samples)-12:]...)
	}
}

func (c *Controller) SampleCount() int {
	return len(c.samples)
}

func (c *Controller) MovingAverage() float64 {
	if len(c.samples) == 0 {
		return 0
	}
	total := 0.0
	for _, value := range c.samples {
		total += value
	}
	return total / float64(len(c.samples))
}

func (c *Controller) SampleSettle() float64 {
	if len(c.samples) < 3 {
		return 0
	}
	return c.MovingAverage()
}
