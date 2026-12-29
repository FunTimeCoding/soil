package raid_tester

import "time"

func New() *Tester {
	return &Tester{time: time.Date(2026, 10, 24, 20, 0, 0, 0, time.Local)}
}
