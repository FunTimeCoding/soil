package time_tick

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"time"
)

func Ticks(
	start time.Time,
	end time.Time,
) []*Tick {
	if end.Sub(start) > constant.TickHourSpan {
		return days(start, end)
	}

	return hours(start, end)
}
