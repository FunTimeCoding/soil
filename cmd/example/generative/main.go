package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/anthropic/claude/example/usage"
	"github.com/funtimecoding/soil/pkg/generative/anthropic/example"
	embed "github.com/funtimecoding/soil/pkg/generative/embed/example"
	gguf "github.com/funtimecoding/soil/pkg/generative/gguf/example"
	langchain "github.com/funtimecoding/soil/pkg/generative/langchain/example"
	"github.com/funtimecoding/soil/pkg/generative/langchain/example/function"
	"github.com/funtimecoding/soil/pkg/generative/model_context/example/anthropic"
	"github.com/funtimecoding/soil/pkg/generative/model_context/example/mark"
	ollama "github.com/funtimecoding/soil/pkg/generative/ollama/example"
	openai "github.com/funtimecoding/soil/pkg/generative/openai/example"
	"github.com/funtimecoding/soil/pkg/interrupt"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			example.Utilization(x)

			if false {
				usage.Usage()
				usage.Debug()
				ollama.Chat(x)
				ollama.Benchmark(x)
				ollama.ClassifyAlert(x)
				ollama.Fast(x)
				ollama.Custom(x)
				ollama.Stream(x)
				ollama.Simple(x)
				ollama.Show(x)
				ollama.List(x)
				ollama.Embed(x)
				embed.Target(x)
				ollama.Running(x)
				ollama.Reachable(x)
				openai.Token()
				openai.Official(x)
				openai.Alternate(x)
				openai.Client()
				example.Official(x)
				example.Alternate(x)
				function.Function(x)
				langchain.Local(x)
				anthropic.Run(x)
				mark.Main(x)
				gguf.Read()
			}
		},
	)
}
