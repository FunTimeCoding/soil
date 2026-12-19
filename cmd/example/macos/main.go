package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/system/macos/example"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			example.Bundle()

			if false {
				example.Sound(x)
				example.Notify()
			}
		},
	)
}
