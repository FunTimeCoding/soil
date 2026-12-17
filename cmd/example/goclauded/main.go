package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/example"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			example.QueryErrors(x)
		},
	)
}
