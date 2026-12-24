package store_tester

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/ollama"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store"
)

func EmbedPending(
	x context.Context,
	s *store.Store,
	o *ollama.Client,
) error {
	now := "2024-01-01T00:00:00Z"
	pending, e := s.PendingEmbeddings(x)

	if e != nil {
		return e
	}

	for _, p := range pending {
		if f := insertEmbeddings(x, s, o, p.Hash, p.Path, p.Body, now); f != nil {
			return f
		}
	}

	return nil
}
