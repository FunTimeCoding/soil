package peer_state

import "time"

type State struct {
	Name     string
	Down     bool
	Detached bool
	Since    time.Time
	Reason   string
	Reported bool
}
