package alert_history

import "time"

type Episode struct {
	Start  time.Time
	End    time.Time
	Labels map[string]string
	Own    bool
	Firing bool
}
