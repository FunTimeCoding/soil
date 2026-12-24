package batch_reading

import "time"

type Reading struct {
	Unpulsed        int
	OldestInputTime time.Time
	NewestInputTime time.Time
	Closed          bool
}
