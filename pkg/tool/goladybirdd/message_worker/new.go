package message_worker

import (
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/message"
	"github.com/funtimecoding/soil/pkg/errors/sentry/recovery"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
)

func New(
	queue <-chan *message.Reply,
	handle func(*message.Reply) error,
	l *logger.Logger,
	r face.Reporter,
) *Worker {
	return &Worker{
		queue:    queue,
		handle:   handle,
		logger:   l,
		reporter: r,
		recovery: recovery.New(l, r),
		stop:     make(chan struct{}),
		done:     make(chan struct{}),
	}
}
