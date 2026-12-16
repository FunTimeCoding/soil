package clock_tester

import "time"

func New(start time.Time) *Clock {
	return &Clock{now: start}
}
