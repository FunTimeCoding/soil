package time_tick

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"time"
)

func days(
	start time.Time,
	end time.Time,
) []*Tick {
	step := int(
		interval(end.Sub(start), constant.TickDayIntervals) / constant.TickDay,
	)
	layout := constant.TickWeekdayLayout

	if end.Sub(start) > constant.TickWeekdaySpan {
		layout = constant.TickDateLayout
	}

	day := time.Date(
		start.Year(),
		start.Month(),
		start.Day(),
		0,
		0,
		0,
		0,
		start.Location(),
	).AddDate(0, 0, 1)
	var result []*Tick

	for ; day.Before(end); day = day.AddDate(0, 0, 1) {
		if day.YearDay()%step != 0 {
			continue
		}

		result = append(result, New(day, day.Format(layout)))
	}

	return result
}
