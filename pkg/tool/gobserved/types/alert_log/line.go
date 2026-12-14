package alert_log

import "time"

type Line struct {
	At    time.Time
	Level string
	Text  string
}
