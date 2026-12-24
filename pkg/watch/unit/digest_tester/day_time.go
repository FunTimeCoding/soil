package digest_tester

import "time"

func DayTime(
	hour int,
	minute int,
) time.Time {
	return time.Date(2026, 9, 8, hour, minute, 0, 0, time.UTC)
}
