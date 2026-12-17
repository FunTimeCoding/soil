package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/generative/ollama"
)

func Fast(x context.Context) {
	o := ollama.NewEnvironment()
	defer o.Close()
	r := o.GenerateFast(x, "One short sentence: What is a car?")
	console.Line(r.Text)
	r.Print()
}
