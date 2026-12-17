package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/generative/ollama"
)

func List(x context.Context) {
	o := ollama.NewEnvironment()
	defer o.Close()

	for _, m := range o.MustList(x) {
		console.Format("Model: %+v\n", m)
	}
}
