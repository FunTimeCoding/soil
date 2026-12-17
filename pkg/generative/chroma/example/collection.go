package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/generative/chroma"
)

func Collection(x context.Context) {
	c := chroma.NewEnvironment()
	defer c.Close()

	for _, l := range c.Collections(x) {
		console.Format("Collection: %s\n", l.Name())
	}
}
