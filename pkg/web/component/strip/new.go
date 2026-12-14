package strip

import "time"

func New(
	start time.Time,
	end time.Time,
) *Strip {
	return &Strip{start: start, end: end}
}
