//go:build local

package main

import (
	"context"
	"github.com/amikos-tech/chroma-go/pkg/api/v2"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/generative/chroma"
	"github.com/funtimecoding/soil/pkg/generative/chroma/example"
	"github.com/funtimecoding/soil/pkg/interrupt"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			c := chroma.NewEnvironment()
			defer c.Close()

			for _, d := range c.Databases(x, v2.NewDefaultTenant()) {
				console.Format("Database: %s\n", d.Name())
			}

			for _, o := range c.Collections(x) {
				console.Format("Collection: %s\n", o.Name())
			}

			if false {
				example.Collection(x)
				example.Client(x)
			}
		},
	)
}
