package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/pushover"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			p := pushover.NewEnvironment()
			defer p.Close()
			errors.PanicOnError(p.Send(x, "test"))
		},
	)
}
