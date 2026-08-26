package store

import (
	"steelpickle/internal/domain"
)

const (
	KeyTension = "tension.current"
	KeyGain    = "tension.gain"
	KeyAcid    = "pickle.acid"
	KeyPump    = "pump.state"
	KeyTrack   = "strip.track"
	KeyRinse   = "pickle.rinse"
	KeyLatch   = "weld.latch"
	KeyWeld    = "weld.record"
	SeamPrefix = "weld.seam."
	KeyEvents  = "audit.events"
	KeyHours   = "pump.hours"
)

type Recovery struct {
	Tension domain.TensionSnapshot
	Gain    float64
	Acid    domain.AcidSnapshot
	Pump    domain.PumpSnapshot
	Track   domain.TrackSnapshot
	Rinse   domain.RinseSnapshot
	Latch   domain.LatchSnapshot
	Weld    domain.WeldRecord
	RunSec  float64
}

func Collect(s *FileStore) (Recovery, error) {
	var rec Recovery
	tension, _, err := LoadJSON[domain.TensionSnapshot](s, KeyTension)
	if err != nil {
		return rec, err
	}
	rec.Tension = tension
	gain, err := LoadFloat(s, KeyGain)
	if err != nil {
		return rec, err
	}
	rec.Gain = gain
	acid, _, err := LoadJSON[domain.AcidSnapshot](s, KeyAcid)
	if err != nil {
		return rec, err
	}
	rec.Acid = acid
	pump, _, err := LoadJSON[domain.PumpSnapshot](s, KeyPump)
	if err != nil {
		return rec, err
	}
	rec.Pump = pump
	track, _, err := LoadJSON[domain.TrackSnapshot](s, KeyTrack)
	if err != nil {
		return rec, err
	}
	rec.Track = track
	rinse, _, err := LoadJSON[domain.RinseSnapshot](s, KeyRinse)
	if err != nil {
		return rec, err
	}
	rec.Rinse = rinse
	latch, _, err := LoadJSON[domain.LatchSnapshot](s, KeyLatch)
	if err != nil {
		return rec, err
	}
	rec.Latch = latch
	weld, _, err := LoadJSON[domain.WeldRecord](s, KeyWeld)
	if err != nil {
		return rec, err
	}
	rec.Weld = weld
	runSec, err := LoadFloat(s, KeyHours)
	if err != nil {
		return rec, err
	}
	rec.RunSec = runSec
	return rec, nil
}
