package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/ollama"
	"github.com/funtimecoding/soil/pkg/generative/ollama/generate_request"
	"github.com/funtimecoding/soil/pkg/generative/ollama/generate_response"
	"github.com/ollama/ollama/api"
)

func Stream(x context.Context) {
	c := make(chan string)
	r := api.GenerateResponse{}
	o := ollama.NewEnvironment()
	defer o.Close()
	go o.MustGenerateStream(
		x,
		generate_request.New().Prompt("One short sentence: What is a car?").Get(),
		c,
		&r,
	)

	for output := range c {
		print(output)
	}

	println()
	generate_response.New(&r).Print()
}
