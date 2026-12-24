package event

import "time"

type Event struct {
	Noun   string
	Author string
	Line   string
	Time   time.Time
}
