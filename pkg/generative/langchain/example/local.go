package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/ollama"
)

func Local(x context.Context) {
	c, newFail := ollama.New(ollama.WithModel(constant.Llama31))
	errors.Panic(newFail)
	query := "very briefly, tell me the difference between a comet and a meteor"

	if false {
		_, streamFail := llms.GenerateFromSinglePrompt(
			x,
			c,
			query,
			llms.WithStreamingFunc(
				func(
					_ context.Context,
					chunk []byte,
				) error {
					console.Format("chunk len=%d: %s\n", len(chunk), chunk)

					return nil
				},
			),
		)
		errors.Panic(streamFail)
	}

	response, generateFail := llms.GenerateFromSinglePrompt(
		x,
		c,
		query,
		llms.WithTemperature(0.0),
	)
	errors.Panic(generateFail)
	console.Format("Response: %s\n", response)
}
