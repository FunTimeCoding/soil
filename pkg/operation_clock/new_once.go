package operation_clock

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
)

func NewOnce(
	name string,
	tick func(context.Context) []error,
	l *logger.Logger,
	r face.Reporter,
) *Clock {
	result := New(name, tick, l, r, 0)
	result.once = true

	return result
}
