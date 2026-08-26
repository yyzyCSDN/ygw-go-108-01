package console

import (
	"shipengine/internal/lube"
)

func (c *Console) Command(action string, id string) error {
	return c.mon.DispatchCommand(lube.Command{
		ID:     id,
		Action: action,
		Seq:    c.nextSeq(),
	})
}

func (c *Console) Telemetry(id string, pressure float64, oilTemp float64, coolant float64) error {
	return c.mon.UpdateTelemetry(id, pressure, oilTemp, coolant)
}
