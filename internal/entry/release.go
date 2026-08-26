package entry

func (c *Controller) SpliceRelease() error {
	if !c.interlockOK() {
		return ErrInterlockHeld
	}
	return nil
}
