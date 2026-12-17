package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/netbox/example"
	"github.com/funtimecoding/soil/pkg/netbox/example/read"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			read.Read(x)

			if false {
				example.Physical(x)
			}
		},
	)
}
