package console

import (
	"sync"

	"shipengine/internal/event"
	"shipengine/internal/lube"
)

type Console struct {
	mu      sync.Mutex
	mon     *lube.Monitor
	history []event.Event
	maxHist int
	seq     uint64
}

func NewConsole(mon *lube.Monitor, bus *event.Bus) *Console {
	console := &Console{
		mon:     mon,
		maxHist: 64,
	}
	if bus != nil {
		kinds := []event.Kind{
			event.KindEngineState,
			event.KindOilPressure,
			event.KindCoolantTemp,
			event.KindTrip,
			event.KindReset,
			event.KindAlarm,
			event.KindRecord,
		}
		for _, kind := range kinds {
			bus.Subscribe(kind, console.recordEvent)
		}
	}
	return console
}

func (c *Console) recordEvent(ev event.Event) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.history = append(c.history, ev)
	if len(c.history) > c.maxHist {
		c.history = append([]event.Event(nil), c.history[len(c.history)-c.maxHist:]...)
	}
}

func (c *Console) nextSeq() uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.seq++
	return c.seq
}

func (c *Console) Events(limit int) []event.Event {
	c.mu.Lock()
	defer c.mu.Unlock()
	start := 0
	if len(c.history) > limit {
		start = len(c.history) - limit
	}
	out := make([]event.Event, 0, len(c.history)-start)
	out = append(out, c.history[start:]...)
	return out
}
