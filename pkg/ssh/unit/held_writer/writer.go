package held_writer

import (
	"io"
	"sync"
	"time"
)

type Writer struct {
	target  io.Writer
	hold    time.Duration
	once    sync.Once
	started chan struct{}
}
