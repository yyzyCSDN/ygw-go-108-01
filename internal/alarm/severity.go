package alarm

type Level string

const (
	LevelInfo    Level = "info"
	LevelWarning Level = "warning"
	LevelFatal   Level = "fatal"
)

func (l Level) Valid() bool {
	switch l {
	case LevelInfo, LevelWarning, LevelFatal:
		return true
	default:
		return false
	}
}

func (l Level) Rank() int {
	switch l {
	case LevelFatal:
		return 3
	case LevelWarning:
		return 2
	case LevelInfo:
		return 1
	default:
		return 0
	}
}
