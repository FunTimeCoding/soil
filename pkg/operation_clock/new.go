package operation_clock

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/recovery"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"time"
)

func New(
	tick func(context.Context) []error,
	l *logger.Logger,
	r face.Reporter,
	interval time.Duration,
) *Clock {
	x, cancel := context.WithCancel(context.Background())

	return &Clock{
		tick:     tick,
		logger:   l,
		reporter: r,
		recovery: recovery.New(l, r),
		interval: interval,
		context:  x,
		cancel:   cancel,
		finished: make(chan struct{}),
		wake:     make(chan struct{}, 1),
	}
}
