package alert_log

import "time"

type Event struct {
	At       time.Time
	Reason   string
	Severity string
	Text     string
	Count    int
}
