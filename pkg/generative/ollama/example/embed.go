package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/generative/ollama"
)

func Embed(x context.Context) {
	o := ollama.NewEnvironment()
	defer o.Close()

	for _, e := range o.MustEmbedding(
		x,
		constant.Llama31,
		"What are embeddings?",
	) {
		console.Format("Embedding: %+v\n", e)
	}
}
