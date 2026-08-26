package auxp

const (
	OverloadLimit = 0.95
	AlarmKind     = "aux_overload"
)

func IsOverloaded(load float64) bool {
	return load >= OverloadLimit
}

func LoadLevel(load float64) string {
	switch {
	case load >= OverloadLimit:
		return "overload"
	case load >= 0.7:
		return "high"
	case load > 0:
		return "normal"
	default:
		return "idle"
	}
}
