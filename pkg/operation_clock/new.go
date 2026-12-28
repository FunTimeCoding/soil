package operation_clock

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/recovery"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/lifecycle/cancel_scope"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"time"
)

func New(
	name string,
	tick func(context.Context) []error,
	l *logger.Logger,
	r face.Reporter,
	interval time.Duration,
) *Clock {
	return &Clock{
		name:     name,
		tick:     tick,
		logger:   l,
		reporter: r,
		recovery: recovery.New(l, r),
		interval: interval,
		scope:    cancel_scope.New(),
		finished: make(chan struct{}),
		wake:     make(chan struct{}, 1),
	}
}
