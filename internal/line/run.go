package line

import (
	"path/filepath"
	"time"

	"steelpickle/internal/audit"
	"steelpickle/internal/domain"
	"steelpickle/internal/dry"
	"steelpickle/internal/entry"
	"steelpickle/internal/event"
	"steelpickle/internal/exit"
	"steelpickle/internal/pickle"
	"steelpickle/internal/pump"
	"steelpickle/internal/store"
	"steelpickle/internal/strip"
	"steelpickle/internal/tension"
	"steelpickle/internal/weld"
)

type Line struct {
	entry   *entry.Controller
	weld    *weld.Welder
	tension *tension.Roller
	pickle  *pickle.Tank
	pump    *pump.Pump
	dry     *dry.Dryer
	exit    *exit.Exit
	strip   *strip.Strip
	audit   *audit.Logger
	store   *store.FileStore
	bus     *event.Bus
	phase   domain.Phase
	handle  string
	coilNo  int
	seq     *Sequence
}

func New(dir string) (*Line, error) {
	st, err := store.NewFileStore(filepath.Join(dir, "snap"))
	if err != nil {
		return nil, err
	}
	bus := event.NewBus()
	aud := audit.New(st, bus)
	ent := entry.New(bus)
	tens := tension.New(st)
	pk := pickle.New(st, bus)
	str := strip.New(st, tens.Gain, pk.Flushed)
	pmp := pump.New(pk, st, bus, str.Stopped)
	ex := exit.New(pk, str, st, bus)
	dr := dry.New(ex.ExhaustOK, st, bus)
	wd := weld.New(ent.ConfirmState, st, bus)
	ent.SetInterlockProvider(wd.InterlockOK)
	ln := &Line{
		entry:   ent,
		weld:    wd,
		tension: tens,
		pickle:  pk,
		pump:    pmp,
		dry:     dr,
		exit:    ex,
		strip:   str,
		audit:   aud,
		store:   st,
		bus:     bus,
		phase:   domain.PhaseIdle,
		seq:     NewSequence(),
	}
	ln.tension.ApplySetpoint(80)
	return ln, nil
}

func (l *Line) LoadCoil(id string, target float64) error {
	l.coilNo++
	l.handle = l.audit.NewHandle()
	if err := l.entry.CoilLoad(id, target); err != nil {
		return err
	}
	return nil
}

func (l *Line) WeldAndSpeedup() error {
	l.phase = domain.PhaseAligning
	l.seq.Begin("weld-and-speedup")
	if err := l.entry.AlignConfirm(); err != nil {
		l.phase = domain.PhaseFault
		l.seq.Record("align-confirm", err)
		return err
	}
	l.seq.Record("align-confirm", nil)
	l.phase = domain.PhaseWelding
	if err := l.weld.GateArc(); err != nil {
		l.phase = domain.PhaseFault
		l.seq.Record("arc-gate", err)
		return err
	}
	l.seq.Record("arc-gate", nil)
	if err := l.weld.Arc(); err != nil {
		l.phase = domain.PhaseFault
		l.seq.Record("arc", err)
		return err
	}
	l.seq.Record("arc", nil)
	if err := l.weld.PersistTension(l.tension.Setpoint()); err != nil {
		l.phase = domain.PhaseFault
		l.seq.Record("tension-persist", err)
		return err
	}
	l.seq.Record("tension-persist", nil)
	if err := l.weld.Splice(); err != nil {
		l.phase = domain.PhaseFault
		l.seq.Record("splice", err)
		return err
	}
	l.seq.Record("splice", nil)
	if err := l.tension.AllowSpeedup(); err != nil {
		l.phase = domain.PhaseFault
		l.seq.Record("speedup", err)
		return err
	}
	l.seq.Record("speedup", nil)
	if err := l.strip.TrackUpdate(l.weld.TrackPoint()); err != nil {
		l.phase = domain.PhaseFault
		l.seq.Record("track-update", err)
		return err
	}
	l.seq.Record("track-update", nil)
	l.phase = domain.PhaseAcidLoop
	return nil
}

func (l *Line) SpliceAndRefresh(pos float64) error {
	l.entry.AlignRefresh(pos)
	l.weld.SetLineSpeed(l.strip.Speed())
	if err := l.weld.ArcPostSplice(); err != nil {
		l.phase = domain.PhaseFault
		return err
	}
	if err := l.weld.Splice(); err != nil {
		l.phase = domain.PhaseFault
		return err
	}
	if err := l.strip.TrackRefresh(l.weld.TrackPoint(), l.weld.SeamID()); err != nil {
		l.phase = domain.PhaseFault
		return err
	}
	return nil
}

func (l *Line) StartAcidLoop(sample float64) error {
	if err := l.checkLevel(sample); err != nil {
		l.seq.Record("level-check", err)
		return err
	}
	l.seq.Record("level-check", nil)
	if err := l.pump.StartGate(); err != nil {
		l.seq.Record("pump-gate", err)
		return err
	}
	l.seq.Record("pump-gate", nil)
	if err := l.pump.Start(); err != nil {
		l.seq.Record("pump-start", err)
		return err
	}
	l.seq.Record("pump-start", nil)
	if err := l.pickle.Rinse(); err != nil {
		l.seq.Record("rinse", err)
		return err
	}
	l.seq.Record("rinse", nil)
	if err := l.exit.SqueezeRollDown(); err != nil {
		l.seq.Record("squeeze-down", err)
		return err
	}
	l.seq.Record("squeeze-down", nil)
	return nil
}

func (l *Line) HeatDryerAndCoil() error {
	if err := l.exit.ExhaustEstablish(); err != nil {
		l.seq.Record("exhaust", err)
		return err
	}
	l.seq.Record("exhaust", nil)
	if err := l.dry.HeatGate(); err != nil {
		l.seq.Record("heat-gate", err)
		return err
	}
	l.seq.Record("heat-gate", nil)
	if err := l.dry.Heat(); err != nil {
		l.seq.Record("heat", err)
		return err
	}
	l.seq.Record("heat", nil)
	l.phase = domain.PhaseDryHeat
	if err := l.CoilChange(); err != nil {
		l.seq.Record("coil-change", err)
		return err
	}
	l.seq.Record("coil-change", nil)
	return nil
}

func (l *Line) CoilChange() error {
	if err := l.exit.CoilChange(); err != nil {
		l.phase = domain.PhaseFault
		return err
	}
	if err := l.entry.CoilChange(); err != nil {
		l.phase = domain.PhaseFault
		return err
	}
	l.phase = domain.PhaseCoilDone
	return nil
}

func (l *Line) StopLine() error {
	l.phase = domain.PhaseStopping
	if err := l.strip.Stop(); err != nil {
		l.phase = domain.PhaseFault
		l.seq.Record("strip-stop", err)
		return err
	}
	l.seq.Record("strip-stop", nil)
	if err := l.pickle.RinseFlush(); err != nil {
		l.phase = domain.PhaseFault
		l.seq.Record("rinse-flush", err)
		return err
	}
	l.seq.Record("rinse-flush", nil)
	if err := l.pump.StopGate(); err != nil {
		l.phase = domain.PhaseFault
		l.seq.Record("pump-gate", err)
		return err
	}
	l.seq.Record("pump-gate", nil)
	if err := l.pump.Stop(); err != nil {
		l.phase = domain.PhaseFault
		l.seq.Record("pump-stop", err)
		return err
	}
	l.seq.Record("pump-stop", nil)
	if err := l.strip.TailRinse(); err != nil {
		l.phase = domain.PhaseFault
		l.seq.Record("tail-rinse", err)
		return err
	}
	l.seq.Record("tail-rinse", nil)
	l.phase = domain.PhaseIdle
	l.bus.Publish(domain.Event{Kind: domain.KindStop, Source: "line", Message: "stopped", At: time.Now()})
	return nil
}

func (l *Line) RecalibrateTension(gain float64) error {
	return l.tension.Recalibrate(gain)
}

func (l *Line) AlarmOvercurrent() error {
	if err := l.weld.Alarm(); err != nil {
		return err
	}
	if err := l.store.Backup(); err != nil {
		return err
	}
	l.audit.RaiseAlarm("weld-overcurrent")
	return nil
}

func (l *Line) ClearWeldAlarm() error {
	if err := l.weld.AlarmClear(); err != nil {
		return err
	}
	l.audit.ClearAlarm("weld-overcurrent")
	return nil
}

func (l *Line) SpliceRelease() error {
	return l.entry.SpliceRelease()
}

func (l *Line) TrackHead(delta float64) {
	l.entry.TrackHead(delta)
}

func (l *Line) AlignOffset(offset float64) {
	l.entry.AlignOffset(offset)
}

func (l *Line) CorrectHead() {
	l.entry.TrackHead(l.entry.Correction())
}

func (l *Line) RampSpeed(target float64) error {
	plan, err := l.tension.PlanSpeedup(target)
	if err != nil {
		return err
	}
	for _, step := range plan.Steps {
		if err := l.tension.ApplyStep(step); err != nil {
			return err
		}
	}
	return nil
}

func (l *Line) ReplenishAcid(volume, target float64) error {
	plan, err := l.pickle.PlanDose(volume, target)
	if err != nil {
		return err
	}
	if !plan.Required {
		return pump.ErrNoReplenish
	}
	if err := l.pump.ReplenishGate(target); err != nil {
		return err
	}
	l.pickle.ApplyDose(plan.Dose, volume)
	return nil
}

func (l *Line) ResumeAcidLoop(sample float64) error {
	if err := l.checkLevel(sample); err != nil {
		return err
	}
	return l.pump.Resume()
}

// checkLevel samples the tank level and keeps the audit alarm list in sync
// with the level interlock: a level that drops below the minimum raises the
// tank-level-low alarm (the one the operator sees), and recovery above the
// minimum clears it. The pickle layer owns reportOK; this layer owns the
// visible alarm because it holds the audit logger.
func (l *Line) checkLevel(sample float64) error {
	wasOK := l.pickle.LevelOK()
	if err := l.pickle.LevelCheck(sample); err != nil {
		return err
	}
	nowOK := l.pickle.LevelOK()
	if !nowOK && wasOK {
		l.audit.RaiseAlarm(pickle.AlarmLevelLow)
	} else if nowOK && !wasOK {
		l.audit.ClearAlarm(pickle.AlarmLevelLow)
	}
	return nil
}

func (l *Line) CalibrateAcid(offset float64) error {
	return l.pickle.Calibrate(offset)
}

func (l *Line) ReheatDryer() error {
	return l.dry.Reheat()
}

func (l *Line) Sag() float64 {
	return l.strip.SagCheck()
}

func (l *Line) TrackETA(target float64) float64 {
	return l.strip.ETA(target)
}

func (l *Line) PersistedTension() (domain.TensionSnapshot, bool, error) {
	return l.tension.PersistedTension()
}

func (l *Line) CoilWeight(entryThick, exitThick, width, length float64) float64 {
	return l.exit.CoilWeight(entryThick, exitThick, width, length)
}

func (l *Line) SetDryerDew(dew float64) {
	l.dry.SetDewPoint(dew)
}

func (l *Line) SetDryerHeat(target float64) error {
	next, err := l.dry.HeatProfile(target)
	if err != nil {
		return err
	}
	l.dry.ApplyProfile(next)
	return nil
}

func (l *Line) TaperExit(base, diameter float64) float64 {
	return l.exit.TaperSetpoint(base, diameter)
}

func (l *Line) SetWeldPower(voltage, current float64) error {
	return l.weld.SetPower(voltage, current)
}

func (l *Line) SetStripSpeed(speed float64) error {
	return l.strip.SetSpeed(speed)
}

func (l *Line) AdvanceStrip(delta float64) {
	l.strip.Advance(delta)
}

func (l *Line) AuditQuery(kind domain.EventKind, limit int) []domain.Event {
	if kind == "" {
		return l.audit.Recent(limit)
	}
	return l.audit.Query(kind, limit)
}

func (l *Line) WeldSeams(limit int) ([]domain.WeldRecord, error) {
	return l.weld.SeamHistory(limit)
}

func (l *Line) PushHeadSample(value float64) {
	l.entry.PushSample(value)
}

func (l *Line) SetShearOffset(offset float64) {
	l.exit.SetShearOffset(offset)
}

func (l *Line) SequenceSnapshot() map[string]any {
	return l.seq.Snapshot()
}

func (l *Line) ClearSequence() {
	l.seq.Clear()
}

type CycleInput struct {
	CoilID  string
	Target  float64
	Level   float64
	Voltage float64
	Current float64
	Speed   float64
}

func (l *Line) ProductionCycle(in CycleInput) error {
	l.seq.Begin("production")
	if err := l.LoadCoil(in.CoilID, in.Target); err != nil {
		l.seq.Record("stage:load-coil", err)
		return err
	}
	l.seq.Record("stage:load-coil", nil)
	if err := l.WeldAndSpeedup(); err != nil {
		l.seq.Record("stage:weld-speedup", err)
		return err
	}
	l.seq.Record("stage:weld-speedup", nil)
	if err := l.StartAcidLoop(in.Level); err != nil {
		l.seq.Record("stage:acid-loop", err)
		return err
	}
	l.seq.Record("stage:acid-loop", nil)
	if err := l.SetStripSpeed(in.Speed); err != nil {
		l.seq.Record("stage:set-speed", err)
		return err
	}
	l.seq.Record("stage:set-speed", nil)
	if err := l.SetWeldPower(in.Voltage, in.Current); err != nil {
		l.seq.Record("stage:set-power", err)
		return err
	}
	l.seq.Record("stage:set-power", nil)
	if err := l.SpliceAndRefresh(in.Target + 30); err != nil {
		l.seq.Record("stage:splice-refresh", err)
		return err
	}
	l.seq.Record("stage:splice-refresh", nil)
	if err := l.HeatDryerAndCoil(); err != nil {
		l.seq.Record("stage:dry-coil", err)
		return err
	}
	l.seq.Record("stage:dry-coil", nil)
	if err := l.StopLine(); err != nil {
		l.seq.Record("stage:stop", err)
		return err
	}
	l.seq.Record("stage:stop", nil)
	return nil
}

func (l *Line) RunReport() map[string]any {
	lastWeld, _, _ := l.Weld().LastWeld()
	backups, _ := l.store.BackupCount()
	pumpPersisted, _, _ := l.Pump().Persisted()
	return map[string]any{
		"phase":       l.phase,
		"coil":        l.Entry().CoilID(),
		"handle":      l.handle,
		"lastSeam":    l.Weld().SeamID(),
		"track":       l.Strip().TrackPosition(),
		"travel":      l.Strip().Travel(),
		"tension":     l.Tension().Setpoint(),
		"gain":        l.Tension().Gain(),
		"pumpRunSec":  l.Pump().RunSeconds(),
		"pumpPersist": pumpPersisted.Running,
		"pumpStarted": l.Pump().StartedAt(),
		"lastWeldPos": lastWeld.Position,
		"heatInput":   lastWeld.HeatInput,
		"backups":     backups,
		"dataDir":     l.store.Dir(),
		"sequence":    l.seq.Snapshot(),
	}
}

func (l *Line) Subscribe(handler event.Handler) {
	kinds := []domain.EventKind{
		domain.KindCoil,
		domain.KindAlign,
		domain.KindArc,
		domain.KindWeld,
		domain.KindTension,
		domain.KindPump,
		domain.KindLevel,
		domain.KindRinse,
		domain.KindDry,
		domain.KindExhaust,
		domain.KindShear,
		domain.KindTrack,
		domain.KindLatch,
		domain.KindAlarm,
		domain.KindRecover,
		domain.KindStop,
		domain.KindAudit,
	}
	for _, kind := range kinds {
		l.bus.Subscribe(kind, handler)
	}
}

func (l *Line) Entry() *entry.Controller {
	return l.entry
}

func (l *Line) Weld() *weld.Welder {
	return l.weld
}

func (l *Line) Tension() *tension.Roller {
	return l.tension
}

func (l *Line) Pickle() *pickle.Tank {
	return l.pickle
}

func (l *Line) Pump() *pump.Pump {
	return l.pump
}

func (l *Line) Dry() *dry.Dryer {
	return l.dry
}

func (l *Line) Exit() *exit.Exit {
	return l.exit
}

func (l *Line) Strip() *strip.Strip {
	return l.strip
}

func (l *Line) Audit() *audit.Logger {
	return l.audit
}
