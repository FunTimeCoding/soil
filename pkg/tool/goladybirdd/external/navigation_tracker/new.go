package navigation_tracker

import "time"

func New(
	window time.Duration,
	limit time.Duration,
) *Tracker {
	return &Tracker{
		started:  make(map[string]int),
		open:     make(map[string]bool),
		locators: make(map[string]string),
		changed:  make(chan struct{}),
		window:   window,
		limit:    limit,
	}
}
