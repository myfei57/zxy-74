package audit

import "steelpickle/internal/domain"

func (l *Logger) Query(kind domain.EventKind, limit int) []domain.Event {
	if limit <= 0 {
		limit = 50
	}
	out := make([]domain.Event, 0)
	for i := len(l.events) - 1; i >= 0; i-- {
		if l.events[i].Kind == kind {
			out = append(out, l.events[i])
			if len(out) >= limit {
				break
			}
		}
	}
	return out
}

func (l *Logger) Recent(limit int) []domain.Event {
	if limit <= 0 {
		return []domain.Event{}
	}
	if len(l.events) <= limit {
		return l.events
	}
	return l.events[len(l.events)-limit:]
}
