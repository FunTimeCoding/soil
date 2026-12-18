package interval

import "time"

func New(
	start time.Time,
	end time.Time,
) *Interval {
	return &Interval{Start: start, End: end}
}
