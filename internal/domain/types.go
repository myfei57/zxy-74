package domain

import "time"

type Phase string

const (
	PhaseIdle     Phase = "idle"
	PhaseAligning Phase = "aligning"
	PhaseWelding  Phase = "welding"
	PhaseAcidLoop Phase = "acid-loop"
	PhaseDryHeat  Phase = "dry-heat"
	PhaseCoilDone Phase = "coil-done"
	PhaseStopping Phase = "stopping"
	PhaseRecover  Phase = "recovering"
	PhaseFault    Phase = "fault"
)

type EventKind string

const (
	KindCoil    EventKind = "coil"
	KindAlign   EventKind = "align"
	KindArc     EventKind = "arc"
	KindWeld    EventKind = "weld"
	KindTension EventKind = "tension"
	KindPump    EventKind = "pump"
	KindLevel   EventKind = "level"
	KindRinse   EventKind = "rinse"
	KindDry     EventKind = "dry"
	KindExhaust EventKind = "exhaust"
	KindShear   EventKind = "shear"
	KindTrack   EventKind = "track"
	KindLatch   EventKind = "latch"
	KindAlarm   EventKind = "alarm"
	KindRecover EventKind = "recover"
	KindStop    EventKind = "stop"
	KindAudit   EventKind = "audit"
)

type Event struct {
	Kind    EventKind
	Source  string
	Message string
	Payload float64
	At      time.Time
}

type Confirm struct {
	OK       bool
	Position float64
	At       time.Time
}

type WeldRecord struct {
	SeamID    string
	Position  float64
	Tension   float64
	HeatInput float64
	At        time.Time
}

type TensionSnapshot struct {
	Value float64
	Gain  float64
	Saved time.Time
}

type AcidSnapshot struct {
	Level  float64
	Offset float64
	Saved  time.Time
}

type PumpSnapshot struct {
	Running bool
	Saved   time.Time
}

type TrackSnapshot struct {
	Position float64
	SeamID   string
	Saved    time.Time
}

type RinseSnapshot struct {
	Active bool
	Saved  time.Time
}

type LatchSnapshot struct {
	Interlock bool
	Alarm     bool
	Saved     time.Time
}
