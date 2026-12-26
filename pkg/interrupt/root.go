package interrupt

import (
	"context"
	"os"
	"os/signal"
	"time"
)

func root(
	grace time.Duration,
	notified ...os.Signal,
) (context.Context, func()) {
	signals := make(chan os.Signal, 2)
	signal.Notify(signals, notified...)
	x, stop := Watch(context.Background(), signals, grace, os.Exit) // goanalyze:ignore root_context

	return x, func() {
		signal.Stop(signals)
		stop()
	}
}
