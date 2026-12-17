package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/vulnerability/national_database/example"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			example.Read(x)
		},
	)
}
