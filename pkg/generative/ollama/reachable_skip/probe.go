package reachable_skip

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/ollama"
	"time"
)

func probe(x context.Context) bool {
	y, cancel := context.WithTimeout(x, 5*time.Second)
	defer cancel()
	c := ollama.NewEnvironment()
	defer c.Close()

	return c.Reachable(y) == nil
}
