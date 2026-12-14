package alert_log

import "time"

func NewEvent(
	at time.Time,
	reason string,
	severity string,
	text string,
) *Event {
	return &Event{
		At:       at,
		Reason:   reason,
		Severity: severity,
		Text:     text,
		Count:    1,
	}
}
