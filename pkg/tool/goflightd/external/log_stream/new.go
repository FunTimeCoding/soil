package log_stream

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"time"
)

func New(
	stream func(x context.Context, s ...string) face.Stream,
	predicate string,
	clock func() time.Time,
	l *logger.Logger,
) *Reader {
	return &Reader{
		stream:    stream,
		predicate: predicate,
		clock:     clock,
		logger:    l,
	}
}
