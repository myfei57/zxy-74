package strip

import "steelpickle/internal/domain"

func (s *Strip) SagCheck() float64 {
	return (s.cachedGain - 1.0) * 10
}

func (s *Strip) RestoreTrack(snap domain.TrackSnapshot) {
	s.track = snap.Position
	s.seamID = snap.SeamID
}
