package operation_clock

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/time/time_of_day"
)

func NewDaily(
	tick func(context.Context) []error,
	l *logger.Logger,
	r face.Reporter,
	at *time_of_day.Time,
) *Clock {
	result := New(tick, l, r, 0)
	result.at = at

	return result
}
