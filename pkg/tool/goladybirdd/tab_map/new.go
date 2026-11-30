package tab_map

import "time"

func New(
	delay time.Duration,
	clock func() time.Time,
) *Map {
	return &Map{
		delay:    delay,
		clock:    clock,
		hosts:    map[string]string{},
		origins:  map[string]map[string]bool{},
		pending:  map[string]time.Time{},
		cleaners: map[string]bool{},
	}
}
