package interrupt

import (
	"context"
	"github.com/funtimecoding/soil/pkg/interrupt/constant"
	"os"
	"time"
)

func Watch(
	parent context.Context,
	signals <-chan os.Signal,
	grace time.Duration,
	exit func(int),
) (context.Context, func()) {
	x, cancel := context.WithCancel(parent)
	done := make(chan struct{})
	go func() {
		select {
		case <-signals:
		case <-done:
			return
		}

		cancel()

		select {
		case <-signals:
			exit(constant.ExitCode)
		case <-time.After(grace):
			exit(constant.ExitCode)
		case <-done:
		}
	}()

	return x, func() {
		close(done)
		cancel()
	}
}
