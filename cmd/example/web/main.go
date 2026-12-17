package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/web/example"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			example.Log(x)

			if false {
				example.Serve()
			}
		},
	)
}
