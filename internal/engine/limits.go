package engine

const (
	MaxEngineSpeed = 510
	MinEngineSpeed = 0
)

func ValidRPM(rpm int) bool {
	return rpm >= MinEngineSpeed && rpm <= MaxEngineSpeed
}

func ClampRPM(rpm int) int {
	if rpm < MinEngineSpeed {
		return MinEngineSpeed
	}
	if rpm > MaxEngineSpeed {
		return MaxEngineSpeed
	}
	return rpm
}
