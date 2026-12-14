package time_tick

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"time"
)

func hours(
	start time.Time,
	end time.Time,
) []*Tick {
	step := int(
		interval(end.Sub(start), constant.TickHourIntervals) / time.Hour,
	)
	at := start.Truncate(time.Hour)

	if !at.After(start) {
		at = at.Add(time.Hour)
	}

	var result []*Tick

	for ; at.Before(end); at = at.Add(time.Hour) {
		if at.Hour()%step != 0 {
			continue
		}

		result = append(result, New(at, at.Format(constant.TickHourLayout)))
	}

	return result
}
