package operation_clock

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/time/daily_time"
)

func NewDaily(
	name string,
	tick func(context.Context) []error,
	l *logger.Logger,
	r face.Reporter,
	at *daily_time.Time,
) *Clock {
	result := New(name, tick, l, r, 0)
	result.tickTime = at

	return result
}
