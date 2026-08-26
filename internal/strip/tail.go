package strip

import "errors"

var (
	ErrStripRun     = errors.New("strip still running")
	ErrTailUnflushed = errors.New("tail rinse not flushed")
)

func (s *Strip) TailRinse() error {
	if s.running {
		return ErrStripRun
	}
	if !s.flushedFn() {
		return ErrTailUnflushed
	}
	s.tailDirty = false
	return nil
}

func (s *Strip) TailDirty() bool {
	return s.tailDirty
}
