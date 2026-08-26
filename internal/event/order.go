package event

import "sync"

type OrderGuard struct {
	mu   sync.Mutex
	last map[string]uint64
}

func NewOrderGuard() *OrderGuard {
	return &OrderGuard{
		last: make(map[string]uint64),
	}
}

func (g *OrderGuard) Accept(id string, seq uint64) bool {
	if seq == 0 {
		return false
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if seq <= g.last[id] {
		return false
	}
	g.last[id] = seq
	return true
}
