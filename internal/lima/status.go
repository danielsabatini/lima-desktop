package lima

// State is the lifecycle state of an instance, as observed from Lima.
type State string

// States reported by Lima. StateUnknown stands for an empty or unrecognized
// status, such as one added by a future release.
const (
	StateRunning       State = "Running"
	StateStopped       State = "Stopped"
	StateBroken        State = "Broken"
	StateInstalling    State = "Installing"
	StateUninitialized State = "Uninitialized"
	StateUnknown       State = "Unknown"
)

// ParseState converts the status printed by limactl.
func ParseState(status string) State {
	switch state := State(status); state {
	case StateRunning, StateStopped, StateBroken, StateInstalling, StateUninitialized:
		return state
	default:
		return StateUnknown
	}
}

// Anomalous reports a state that needs the attention of the user.
func (s State) Anomalous() bool {
	switch s {
	case StateRunning, StateStopped, StateInstalling:
		return false
	default:
		return true
	}
}
