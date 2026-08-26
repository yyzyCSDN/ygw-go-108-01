package safety

import (
	"time"

	"shipengine/internal/event"
)

type TripEvent struct {
	EngineID string
	Reason   string
	At       time.Time
}

type ResetEvent struct {
	EngineID string
	At       time.Time
}

func PublishTrip(bus *event.Bus, info TripInfo) event.Event {
	return bus.Publish(info.EngineID, event.KindTrip, TripEvent{
		EngineID: info.EngineID,
		Reason:   info.Reason,
		At:       info.At,
	})
}

func PublishReset(bus *event.Bus, id string) event.Event {
	return bus.Publish(id, event.KindReset, ResetEvent{
		EngineID: id,
		At:       time.Now().UTC(),
	})
}
