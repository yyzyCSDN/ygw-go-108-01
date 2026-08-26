package event

import "time"

type Kind string

const (
	KindEngineState Kind = "engine.state"
	KindOilPressure Kind = "lube.oil_pressure"
	KindCoolantTemp Kind = "lube.coolant_temp"
	KindTrip        Kind = "safety.trip"
	KindReset       Kind = "safety.reset"
	KindAlarm       Kind = "alarm.raised"
	KindRecord      Kind = "record.append"
)

type Event struct {
	ID      string
	Seq     uint64
	Kind    Kind
	Payload any
	At      time.Time
}

func New(id string, seq uint64, kind Kind, payload any) Event {
	return Event{
		ID:      id,
		Seq:     seq,
		Kind:    kind,
		Payload: payload,
		At:      time.Now().UTC(),
	}
}
