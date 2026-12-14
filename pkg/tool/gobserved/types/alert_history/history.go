package alert_history

import "time"

type History struct {
	Severity string
	Start    time.Time
	End      time.Time
	Episodes []*Episode
}
