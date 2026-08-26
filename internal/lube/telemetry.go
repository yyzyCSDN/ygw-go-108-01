package lube

import "shipengine/internal/alarm"

type sensors struct {
	pressure float64
	oilTemp  float64
	coolant  float64
}

func (s *sensors) update(pressure float64, oilTemp float64, coolant float64) {
	s.pressure = pressure
	s.oilTemp = oilTemp
	s.coolant = coolant
}

func (s *sensors) live() alarm.Snapshot {
	return alarm.Snapshot{
		Pressure: s.pressure,
		OilTemp:  s.oilTemp,
		Coolant:  s.coolant,
	}
}
