package interrupt

import (
	"context"
	"os"
	"os/signal"
	"syscall"
)

func DaemonContext() (context.Context, func()) {
	signals := make(chan os.Signal, 2)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	x, stop := Watch(context.Background(), signals, 0, os.Exit)

	return x, func() {
		signal.Stop(signals)
		stop()
	}
}
