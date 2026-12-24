package outage

import "time"

type OutageError struct {
	Peer      string
	StartTime time.Time
	Duration  time.Duration
	cause     error
}
