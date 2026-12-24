package alert_log

import "time"

type Event struct {
	Time     time.Time
	Reason   string
	Severity string
	Text     string
	Count    int
}
