package cruise_reading

import "time"

type Reading struct {
	Closed        bool
	StateKnown    bool
	Idle          bool
	IdleStartTime time.Time
	Grace         time.Duration
}
