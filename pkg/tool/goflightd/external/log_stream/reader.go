package log_stream

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"time"
)

type Reader struct {
	stream    func(x context.Context, s ...string) face.Stream
	predicate string
	clock     func() time.Time
	logger    *logger.Logger
}
