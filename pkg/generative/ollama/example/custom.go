package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/generative/ollama"
	"github.com/funtimecoding/soil/pkg/generative/ollama/generate_request"
)

func Custom(x context.Context) {
	o := ollama.NewEnvironment(ollama.WithSecure(true))
	defer o.Close()
	console.Format("Version: %s\n", o.MustVersion(x))
	r := o.MustGenerate(
		x,
		generate_request.New().Prompt("One short sentence: What is a car?").Model(
			"codellama:7b",
		),
	)
	console.Line(r.Text)
	r.Print()
}
