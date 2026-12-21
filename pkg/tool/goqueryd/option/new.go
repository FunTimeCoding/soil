package option

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/generative/embed"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/external/cross_encoder"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/external/embed_counter"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/face"
)

func New() *Query {
	return &Query{
		Embedder: embed.NewEnvironment,
		Reranker: func() face.Reranker {
			result, e := cross_encoder.NewEnvironment()
			errors.Panic(e)

			return result
		},
		EmbedCounter: func() face.EmbedCounter {
			result, e := embed_counter.NewEnvironment()
			errors.Panic(e)

			return result
		},
	}
}
