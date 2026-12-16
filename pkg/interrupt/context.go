package interrupt

import (
	"context"
	"github.com/funtimecoding/soil/pkg/interrupt/constant"
	"os"
	"os/signal"
	"syscall"
)

func Context() (context.Context, func()) {
	signals := make(chan os.Signal, 2)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	x, stop := Watch(context.Background(), signals, constant.Grace, os.Exit)

	return x, func() {
		signal.Stop(signals)
		stop()
	}
}
