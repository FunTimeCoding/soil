package reply_consumer

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/message"
	"github.com/funtimecoding/soil/pkg/errors/sentry/recovery"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
)

func New(
	queue <-chan *message.Reply,
	handle func(context.Context, *message.Reply) error,
	l *logger.Logger,
	r face.Reporter,
) *Consumer {
	x, cancel := context.WithCancel(context.Background())

	return &Consumer{
		queue:    queue,
		handle:   handle,
		logger:   l,
		reporter: r,
		recovery: recovery.New(l, r),
		context:  x,
		cancel:   cancel,
		stop:     make(chan struct{}),
		done:     make(chan struct{}),
	}
}
