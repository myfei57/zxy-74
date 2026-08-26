package event

import (
	"sync/atomic"
	"testing"

	"steelpickle/internal/domain"
)

func TestPublishDeliversToSubscribers(t *testing.T) {
	bus := NewBus()
	var count int32
	bus.Subscribe(domain.KindCoil, func(ev domain.Event) {
		atomic.AddInt32(&count, 1)
	})
	bus.Publish(domain.Event{Kind: domain.KindCoil, Message: "a"})
	bus.Publish(domain.Event{Kind: domain.KindCoil, Message: "b"})
	if got := atomic.LoadInt32(&count); got != 2 {
		t.Fatalf("deliveries = %d", got)
	}
}

func TestUnsubscribeStopsDelivery(t *testing.T) {
	bus := NewBus()
	var count int32
	cancel := bus.Subscribe(domain.KindAlign, func(ev domain.Event) {
		atomic.AddInt32(&count, 1)
	})
	cancel()
	bus.Publish(domain.Event{Kind: domain.KindAlign})
	if got := atomic.LoadInt32(&count); got != 0 {
		t.Fatalf("deliveries = %d", got)
	}
}

func TestKindFiltering(t *testing.T) {
	bus := NewBus()
	var count int32
	bus.Subscribe(domain.KindArc, func(ev domain.Event) {
		atomic.AddInt32(&count, 1)
	})
	bus.Publish(domain.Event{Kind: domain.KindWeld})
	bus.Publish(domain.Event{Kind: domain.KindArc})
	if got := atomic.LoadInt32(&count); got != 1 {
		t.Fatalf("deliveries = %d", got)
	}
}
