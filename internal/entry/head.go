package entry

func (c *Controller) TrackHead(delta float64) {
	c.headPos += delta
}

func (c *Controller) HeadPosition() float64 {
	return c.headPos
}
