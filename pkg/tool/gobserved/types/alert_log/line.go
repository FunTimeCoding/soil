package alert_log

import "time"

type Line struct {
	Time  time.Time
	Level string
	Text  string
}
