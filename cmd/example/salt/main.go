package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/provision/salt/example"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			example.Keys(x)

			if false {
				example.Accept(x)
				example.Jobs(x)
				example.Minions(x)
			}
		},
	)
}
