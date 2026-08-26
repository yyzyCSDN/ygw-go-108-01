package engine

const (
	CruiseSpeed = 480
	LowSpeedSet = 320
	IdleSpeed   = 0
)

func SpeedSetpoint(pressure float64) int {
	switch {
	case pressure < 0.15:
		return IdleSpeed
	case pressure < LowPressureTripLimit:
		return LowSpeedSet
	default:
		return CruiseSpeed
	}
}

const LowPressureTripLimit = 0.18
