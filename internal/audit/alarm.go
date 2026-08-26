package audit

import (
	"time"

	"steelpickle/internal/domain"
)

func (l *Logger) RaiseAlarm(id string) {
	l.alarms[id] = true
	l.bus.Publish(domain.Event{Kind: domain.KindAudit, Source: "audit", Message: id, At: time.Now()})
}

func (l *Logger) ClearAlarm(id string) {
	delete(l.alarms, id)
	l.bus.Publish(domain.Event{Kind: domain.KindAudit, Source: "audit", Message: id, At: time.Now()})
}

func (l *Logger) ActiveAlarms() []string {
	out := make([]string, 0)
	for id, active := range l.alarms {
		if active {
			out = append(out, id)
		}
	}
	return out
}
