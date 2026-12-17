package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/opnsense/example"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			example.UnknownHost(x)

			if false {
				example.Read(x)
			}
		},
	)
}
