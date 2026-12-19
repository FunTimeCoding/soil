package clock_tester

import (
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"time"
)

func (o *Tester) Clock() *operation_clock.Clock {
	o.t.Helper()

	if o.clock != nil {
		return o.clock
	}

	o.clock = operation_clock.New(
		o.Service().Refresh,
		logger.New(o.t.Context()),
		o.Reporter,
		time.Hour,
	)
	o.t.Cleanup(o.clock.Close)

	return o.clock
}
