package strip

func (s *Strip) Stop() error {
	s.running = false
	s.tailDirty = true
	return nil
}

func (s *Strip) Stopped() bool {
	return !s.running
}

func (s *Strip) Running() bool {
	return s.running
}
