package weld

import (
	"time"

	"steelpickle/internal/domain"
	"steelpickle/internal/store"
)

func (w *Welder) Alarm() error {
	w.alarm = true
	w.latch = true
	if err := w.saveLatch(); err != nil {
		return err
	}
	w.bus.Publish(domain.Event{Kind: domain.KindAlarm, Source: "weld", Message: "overcurrent", At: time.Now()})
	return nil
}

func (w *Welder) AlarmClear() error {
	w.alarm = false
	w.latch = false
	if err := w.saveLatch(); err != nil {
		return err
	}
	w.bus.Publish(domain.Event{Kind: domain.KindLatch, Source: "weld", Message: "interlock released", At: time.Now()})
	return nil
}

func (w *Welder) InterlockOK() bool {
	return !w.latch
}

func (w *Welder) AlarmActive() bool {
	return w.alarm
}

func (w *Welder) saveLatch() error {
	return store.SaveJSON(w.store, store.KeyLatch, domain.LatchSnapshot{
		Interlock: w.latch,
		Alarm:     w.alarm,
		Saved:     time.Now(),
	})
}

func (w *Welder) RestoreLatch(snap domain.LatchSnapshot) {
	w.latch = snap.Interlock
	w.alarm = snap.Alarm
}
