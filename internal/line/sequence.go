package line

import (
	"sync"
	"time"
)

type StepRecord struct {
	Name   string
	OK     bool
	Detail string
	At     time.Time
}

type Sequence struct {
	mu      sync.Mutex
	label   string
	started time.Time
	steps   []StepRecord
}

func NewSequence() *Sequence {
	return &Sequence{}
}

func (s *Sequence) Begin(label string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.label = label
	s.started = time.Now()
	s.steps = s.steps[:0]
}

func (s *Sequence) Record(name string, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	detail := ""
	if err != nil {
		detail = err.Error()
	}
	s.steps = append(s.steps, StepRecord{Name: name, OK: err == nil, Detail: detail, At: time.Now()})
}

func (s *Sequence) Snapshot() map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	steps := make([]map[string]any, 0, len(s.steps))
	for _, step := range s.steps {
		steps = append(steps, map[string]any{
			"name":   step.Name,
			"ok":     step.OK,
			"detail": step.Detail,
			"at":     step.At,
		})
	}
	return map[string]any{
		"label":   s.label,
		"started": s.started,
		"steps":   steps,
	}
}

func (s *Sequence) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.steps = s.steps[:0]
	s.label = ""
	s.started = time.Time{}
}
