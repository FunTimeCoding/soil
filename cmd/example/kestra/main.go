package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/kestra/example"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			example.Read(x)
		},
	)
}
