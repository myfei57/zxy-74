package strip

import (
	"time"

	"steelpickle/internal/domain"
	"steelpickle/internal/store"
)

type Strip struct {
	store       *store.FileStore
	gainFn      func() float64
	flushedFn   func() bool
	track       float64
	seamID      string
	running     bool
	tailDirty   bool
	speed       float64
	travel      float64
	pending     float64
	pendingSeam string
}

func New(st *store.FileStore, gainFn func() float64, flushedFn func() bool) *Strip {
	return &Strip{store: st, gainFn: gainFn, flushedFn: flushedFn, running: true, tailDirty: true}
}

func (s *Strip) TrackUpdate(pos float64) error {
	s.track = pos
	s.pending = 0
	s.pendingSeam = ""
	return store.SaveJSON(s.store, store.KeyTrack, domain.TrackSnapshot{Position: pos, SeamID: s.seamID, Saved: time.Now()})
}

func (s *Strip) TrackRefresh(pos float64, seamID string) error {
	// Commit the refreshed weld point immediately so the exit shear cuts at
	// the seam just welded rather than the previous one. A staged/pending
	// value leaves TrackPosition() on the old weld while the shear is armed,
	// which severs good strip and produces a reject coil.
	s.track = pos
	s.seamID = seamID
	s.pending = 0
	s.pendingSeam = ""
	return store.SaveJSON(s.store, store.KeyTrack, domain.TrackSnapshot{Position: pos, SeamID: seamID, Saved: time.Now()})
}

func (s *Strip) TrackPosition() float64 {
	return s.track
}

func (s *Strip) SeamID() string {
	if s.pendingSeam != "" {
		return s.pendingSeam
	}
	return s.seamID
}

// ShearPermit gates the exit shear: the shear may only drop when a weld seam
// exists and the tracking point has been committed to that seam. While a track
// refresh is staged (pending) but not yet applied, TrackPosition() would still
// report the previous weld, so the shear must stay locked to avoid cutting good
// strip at the stale location.
func (s *Strip) ShearPermit() bool {
	return s.seamID != "" && s.track > 0 && s.pending == 0 && s.pendingSeam == ""
}
