package events

import (
	"reflect"
	"sync"

	"github.com/rs/zerolog/log"
)

type Bus interface {
	Publish(msg Message)
	Subscribe(eventType string, handler func(Message))
	SubscribeAll(handler func(Message))
	Unsubscribe(eventType string, handler func(Message))
}

type InMemoryBus struct {
	mu          sync.RWMutex
	handlers    map[string][]func(Message)
	allHandlers []func(Message)
}

func NewBus() Bus {
	return &InMemoryBus{
		handlers: make(map[string][]func(Message)),
	}
}

func (b *InMemoryBus) Publish(msg Message) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	log.Debug().Str("type", msg.Type).Msg("publishing event")

	for _, h := range b.handlers[msg.Type] {
		go h(msg)
	}

	for _, h := range b.allHandlers {
		go h(msg)
	}
}

func (b *InMemoryBus) Subscribe(eventType string, handler func(Message)) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.handlers[eventType] = append(b.handlers[eventType], handler)
	log.Debug().Str("type", eventType).Msg("subscribed to event")
}

func (b *InMemoryBus) SubscribeAll(handler func(Message)) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.allHandlers = append(b.allHandlers, handler)
	log.Debug().Msg("subscribed to all events")
}

func (b *InMemoryBus) Unsubscribe(eventType string, handler func(Message)) {
	b.mu.Lock()
	defer b.mu.Unlock()

	handlers := b.handlers[eventType]
	target := reflect.ValueOf(handler).Pointer()
	for i, h := range handlers {
		if reflect.ValueOf(h).Pointer() == target {
			b.handlers[eventType] = append(handlers[:i], handlers[i+1:]...)
			log.Debug().Str("type", eventType).Msg("unsubscribed from event")
			return
		}
	}
}
