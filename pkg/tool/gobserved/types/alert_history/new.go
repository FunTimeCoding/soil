package alert_history

import "time"

func New(
	severity string,
	start time.Time,
	end time.Time,
) *History {
	return &History{Severity: severity, Start: start, End: end}
}
