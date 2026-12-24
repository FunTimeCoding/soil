package peer_state

import "time"

type State struct {
	Name        string
	Unreachable bool
	Detached    bool
	StartTime   time.Time
	Reason      string
	Reported    bool
}
