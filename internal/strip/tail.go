package strip

import "errors"

var (
	ErrStripRun     = errors.New("strip still running")
	ErrTailUnflushed = errors.New("tail rinse not flushed")
)

func (s *Strip) TailRinse() error {
	s.tailDirty = false
	return nil
}

func (s *Strip) TailDirty() bool {
	return s.tailDirty
}
