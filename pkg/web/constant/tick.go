package constant

import "time"

const (
	TickDay           = 24 * time.Hour
	TickHourSpan      = 48 * time.Hour
	TickWeekdaySpan   = 7 * TickDay
	TickMaximum       = 8
	TickHourLayout    = "15:04"
	TickWeekdayLayout = "Mon"
	TickDateLayout    = "Jan 2"
)

var TickHourIntervals = []time.Duration{
	time.Hour,
	2 * time.Hour,
	3 * time.Hour,
	6 * time.Hour,
	12 * time.Hour,
}

var TickDayIntervals = []time.Duration{
	TickDay,
	2 * TickDay,
	5 * TickDay,
	7 * TickDay,
	14 * TickDay,
}
