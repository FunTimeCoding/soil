package store_tester

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/generative/ollama"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/external/cross_encoder/mock_reranker"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/chunk"
)

func insertEmbeddings(
	x context.Context,
	s *store.Store,
	o *ollama.Client,
	hash string,
	path string,
	body string,
	now string,
) error {
	r := mock_reranker.New()
	defer errors.LogClose(r)
	chunks := chunk.Document(body, path, r)
	texts := make([]string, len(chunks))

	for i, c := range chunks {
		texts[i] = c.Text
	}

	embeddings, e := o.Embed(x, texts)

	if e != nil {
		return e
	}

	for i, embedding := range embeddings {
		if f := s.InsertEmbedding(
			x,
			hash,
			i,
			chunks[i].Position,
			embedding,
			now,
		); f != nil {
			return f
		}
	}

	return nil
}
