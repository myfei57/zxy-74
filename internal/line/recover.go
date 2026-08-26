package line

import (
	"time"

	"steelpickle/internal/domain"
	"steelpickle/internal/store"
)

func (l *Line) Recover() error {
	l.phase = domain.PhaseRecover
	rec, err := store.Collect(l.store)
	if err != nil {
		l.phase = domain.PhaseFault
		return err
	}
	if err := l.audit.Restore(); err != nil {
		l.phase = domain.PhaseFault
		return err
	}
	if rec.Gain > 0 {
		if err := l.tension.Recalibrate(rec.Gain); err != nil {
			l.phase = domain.PhaseFault
			return err
		}
	}
	l.weld.RestoreLatch(rec.Latch)
	l.weld.RestoreTension(rec.Tension)
	l.tension.RestoreTension(rec.Tension)
	l.pickle.RestoreAcid(rec.Acid)
	l.pickle.RestoreRinse(rec.Rinse.Active)
	// Recompute the level interlock from the restored acid level so a pump
	// that was running before the crash does not come back spinning against
	// an unconfirmed (low) tank level. checkLevel also raises/clears the
	// tank-level-low audit alarm to match the restored state.
	if err := l.checkLevel(rec.Acid.Level); err != nil {
		l.phase = domain.PhaseFault
		return err
	}
	// If the restored level is below the minimum, force the pump back to a
	// safe stopped state rather than restoring a dry-running pump.
	if rec.Pump.Running && !l.pickle.LevelOK() {
		l.pump.Restore(domain.PumpSnapshot{Running: false})
	} else {
		l.pump.Restore(rec.Pump)
	}
	l.pump.RestoreRun(rec.RunSec)
	l.strip.RestoreTrack(rec.Track)
	if rec.Rinse.Active {
		if err := l.pickle.RinseStop(); err != nil {
			l.phase = domain.PhaseFault
			return err
		}
	}
	if err := l.exit.RecoverLift(); err != nil {
		l.phase = domain.PhaseFault
		return err
	}
	l.bus.Publish(domain.Event{Kind: domain.KindRecover, Source: "line", Message: "recovered", At: time.Now()})
	l.phase = domain.PhaseIdle
	return nil
}
