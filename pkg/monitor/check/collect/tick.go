package collect

import (
	"context"
	"github.com/funtimecoding/soil/pkg/monitor/constant"
	"time"
)

func tick(
	x context.Context,
	lastRuns map[string]*LastRun,
	t time.Time,
) {
	for _, s := range constant.Collectors {
		if r, okay := lastRuns[s.Name]; okay {
			if t.Sub(r.Time) >= s.Interval {
				r.Time = t
				runTime(x, s, t)
			}
		} else {
			lastRuns[s.Name] = &LastRun{Command: s.Name, Time: t}
			runTime(x, s, t)
		}
	}
}
