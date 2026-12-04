package held_writer

import (
	"io"
	"time"
)

func New(
	target io.Writer,
	hold time.Duration,
) *Writer {
	return &Writer{target: target, hold: hold, started: make(chan struct{})}
}
