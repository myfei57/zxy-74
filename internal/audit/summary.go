package audit

import "steelpickle/internal/domain"

func (l *Logger) Summary() map[domain.EventKind]int {
	out := make(map[domain.EventKind]int)
	for _, ev := range l.events {
		out[ev.Kind]++
	}
	return out
}
