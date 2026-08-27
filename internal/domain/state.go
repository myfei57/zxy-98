package domain

type State int

const (
	StateStopped State = iota
	StateStarting
	StateRunning
	StateTripped
	StateStopping
)

var stateNames = map[State]string{
	StateStopped:  "stopped",
	StateStarting: "starting",
	StateRunning:  "running",
	StateTripped:  "tripped",
	StateStopping: "stopping",
}

var stateValues = map[string]State{
	"stopped":  StateStopped,
	"starting": StateStarting,
	"running":  StateRunning,
	"tripped":  StateTripped,
	"stopping": StateStopping,
}

func (s State) String() string {
	if name, ok := stateNames[s]; ok {
		return name
	}
	return "unknown"
}

func ParseState(name string) (State, bool) {
	state, ok := stateValues[name]
	return state, ok
}

func (s State) Stable() bool {
	return s == StateRunning || s == StateStopped
}

func (s State) Moving() bool {
	return s == StateStarting || s == StateStopping
}

func (s State) ChineseName() string {
	switch s {
	case StateStopped:
		return "停机"
	case StateStarting:
		return "升速中"
	case StateRunning:
		return "运行"
	case StateTripped:
		return "跳闸"
	case StateStopping:
		return "停运中"
	default:
		return "未知"
	}
}
