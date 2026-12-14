package time_tick

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"time"
)

func interval(
	span time.Duration,
	choices []time.Duration,
) time.Duration {
	for _, d := range choices {
		if int(span/d) <= constant.TickMaximum {
			return d
		}
	}

	return choices[len(choices)-1]
}
