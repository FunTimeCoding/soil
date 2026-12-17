package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/generative/ollama"
)

func Running(x context.Context) {
	o := ollama.NewEnvironment()
	defer o.Close()

	for _, m := range o.MustRunning(x) {
		console.Format("Running: %+v\n", m)
	}
}
