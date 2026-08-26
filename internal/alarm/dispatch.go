package alarm

import (
	"time"

	"shipengine/internal/event"
	"shipengine/internal/record"
)

type Dispatcher struct {
	bus *event.Bus
	rec *record.Recorder
}

func NewDispatcher(bus *event.Bus, rec *record.Recorder) *Dispatcher {
	return &Dispatcher{bus: bus, rec: rec}
}

func (d *Dispatcher) Dispatch(alarm Alarm) {
	if d.bus != nil {
		d.bus.Publish(alarm.EngineID, event.KindAlarm, alarm)
	}
	if d.rec != nil {
		entry := record.Entry{
			At:       time.Now().UTC(),
			EngineID: alarm.EngineID,
			Kind:     "alarm",
			Message:  string(alarm.Level) + " " + alarm.Kind + " " + alarm.Message,
		}
		_ = d.rec.Append(entry)
	}
}
