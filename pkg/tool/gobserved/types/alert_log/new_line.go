package alert_log

import "time"

func NewLine(
	at time.Time,
	level string,
	text string,
) *Line {
	return &Line{Time: at, Level: level, Text: text}
}
