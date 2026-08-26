package entry

func (c *Controller) AlignOffset(offset float64) {
	c.target += offset
}

func (c *Controller) CenterError() float64 {
	return c.target - c.headPos
}

func (c *Controller) Correction() float64 {
	delta := c.CenterError()
	if delta > 2 {
		return 2
	}
	if delta < -2 {
		return -2
	}
	return delta
}
