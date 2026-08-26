package alarm

const (
	LowPressureLimit     = 0.18
	HighOilTempLimit     = 82.0
	HighCoolantTempLimit = 78.0
	LowAuxLoadLimit      = 0.92
)

const (
	KindOilPressureLow = "oil_pressure_low"
	KindOilTempHigh    = "oil_temp_high"
	KindCoolantHigh    = "coolant_temp_high"
	KindTripActive     = "trip_active"
	KindAuxOverload    = "aux_overload"
)

type Snapshot struct {
	Pressure float64
	OilTemp  float64
	Coolant  float64
}
