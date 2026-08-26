package event

import (
	"sync"

	"steelpickle/internal/domain"
)

type Handler func(domain.Event)

type subscription struct {
	id      uint64
	handler Handler
}

type Bus struct {
	mu   sync.Mutex
	next uint64
	subs map[domain.EventKind][]subscription
}

func NewBus() *Bus {
	return &Bus{subs: make(map[domain.EventKind][]subscription)}
}

func (b *Bus) Publish(ev domain.Event) {
	b.mu.Lock()
	list := make([]Handler, 0)
	for _, sub := range b.subs[ev.Kind] {
		list = append(list, sub.handler)
	}
	b.mu.Unlock()
	for _, handler := range list {
		handler(ev)
	}
}

func (b *Bus) Subscribe(kind domain.EventKind, handler Handler) func() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.next++
	id := b.next
	b.subs[kind] = append(b.subs[kind], subscription{id: id, handler: handler})
	return func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		kept := b.subs[kind][:0]
		for _, sub := range b.subs[kind] {
			if sub.id != id {
				kept = append(kept, sub)
			}
		}
		b.subs[kind] = kept
	}
}
