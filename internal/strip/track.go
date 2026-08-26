package strip

import (
	"time"

	"steelpickle/internal/domain"
	"steelpickle/internal/store"
)

type Strip struct {
	store     *store.FileStore
	gainFn    func() float64
	flushedFn func() bool
	track     float64
	seamID    string
	running   bool
	tailDirty bool
	speed     float64
	travel    float64
	cachedGain float64
}

func New(st *store.FileStore, gainFn func() float64, flushedFn func() bool) *Strip {
	return &Strip{store: st, gainFn: gainFn, flushedFn: flushedFn, running: true, tailDirty: true, cachedGain: gainFn()}
}

func (s *Strip) TrackUpdate(pos float64) error {
	s.track = pos
	return store.SaveJSON(s.store, store.KeyTrack, domain.TrackSnapshot{Position: pos, Saved: time.Now()})
}

func (s *Strip) TrackRefresh(pos float64, seamID string) error {
	s.track = pos
	s.seamID = seamID
	return store.SaveJSON(s.store, store.KeyTrack, domain.TrackSnapshot{Position: pos, SeamID: seamID, Saved: time.Now()})
}

func (s *Strip) TrackPosition() float64 {
	return s.track
}

func (s *Strip) SeamID() string {
	return s.seamID
}

func (s *Strip) ShearPermit() bool {
	return s.seamID != "" && s.track > 0
}
