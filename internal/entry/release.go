package entry

func (c *Controller) SpliceRelease() error {
	if c.alarmSeen {
		return ErrInterlockHeld
	}
	return nil
}
