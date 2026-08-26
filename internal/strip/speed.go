package strip

import (
	"errors"
	"math"
)

var ErrNoSpeed = errors.New("strip speed not set")

func (s *Strip) SetSpeed(speed float64) error {
	if speed < 0 {
		return ErrNoSpeed
	}
	s.speed = speed
	return nil
}

func (s *Strip) Speed() float64 {
	return s.speed
}

func (s *Strip) Advance(delta float64) {
	s.travel += delta
	s.track += delta
}

func (s *Strip) Travel() float64 {
	return s.travel
}

func (s *Strip) ETA(target float64) float64 {
	remaining := target - s.track
	if remaining <= 0 || s.speed <= 0 {
		return 0
	}
	return math.Round(remaining / s.speed)
}
