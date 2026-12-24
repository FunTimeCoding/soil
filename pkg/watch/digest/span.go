package digest

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	timeConstant "github.com/funtimecoding/soil/pkg/time/constant"
	"github.com/funtimecoding/soil/pkg/watch/digest/event"
)

func span(events []*event.Event) string {
	first := events[0].Time.Format(timeConstant.HourMinute)
	last := events[len(events)-1].Time.Format(timeConstant.HourMinute)

	if first == last {
		return first
	}

	return join.Empty(first, "-", last)
}
