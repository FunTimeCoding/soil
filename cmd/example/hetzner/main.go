package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/hetzner/example"
	"github.com/funtimecoding/soil/pkg/interrupt"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			example.Read(x)
		},
	)
}
