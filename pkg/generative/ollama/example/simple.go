package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/generative/ollama"
)

func Simple(x context.Context) {
	o := ollama.NewEnvironment()
	defer o.Close()
	console.Line(o.GenerateSimple(x, "What is a car?").Text)
}
