package pulse_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/pulse"
	"time"
)

func Settled(now time.Time) *pulse.Reading {
	r := pulse.New()
	r.Unpulsed = 1
	r.OldestInputTime = now.Add(-constant.QuietWindow - time.Minute)
	r.NewestInputTime = now.Add(-constant.QuietWindow - time.Minute)

	return r
}
