package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/example/notify"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			notify.Notify(x)
		},
	)
}
