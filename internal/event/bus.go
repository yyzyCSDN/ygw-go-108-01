package event

import "sync"

type Handler func(Event)

type Bus struct {
	mu       sync.Mutex
	seq      uint64
	handlers map[Kind][]Handler
}

func NewBus() *Bus {
	return &Bus{handlers: make(map[Kind][]Handler)}
}

func (b *Bus) NextSeq() uint64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.seq++
	return b.seq
}

func (b *Bus) Publish(id string, kind Kind, payload any) Event {
	seq := b.NextSeq()
	ev := New(id, seq, kind, payload)
	b.Deliver(ev)
	return ev
}

func (b *Bus) Subscribe(kind Kind, handler Handler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers[kind] = append(b.handlers[kind], handler)
}

func (b *Bus) Deliver(ev Event) {
	b.mu.Lock()
	handlers := make([]Handler, 0, 4)
	for _, handler := range b.handlers[ev.Kind] {
		handlers = append(handlers, handler)
	}
	b.mu.Unlock()
	for _, handler := range handlers {
		handler(ev)
	}
}
