package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/chunk"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/record"
	"time"
)

func (s *Service) embedDocument(
	x context.Context,
	hash string,
	path string,
	body string,
) (int, error) {
	chunks := chunk.Document(body, path, s.reranker)
	refusals := s.oversizeRefusals(chunks)
	embeddings, e := s.embedFitting(x, chunks, refusals)

	if e != nil {
		return 0, e
	}

	outcomes := make([]record.Chunk, len(chunks))
	result := 0
	var refused error

	for i, c := range chunks {
		outcomes[i] = record.Chunk{Sequence: i, Position: c.Position}

		if refusals[i] != nil {
			outcomes[i].Refusal = refusals[i].Error()

			if refused == nil {
				refused = refusals[i]
			}

			continue
		}

		outcomes[i].Vector = embeddings[i]
		result++
	}

	if f := s.store.SaveEmbeddings(
		x,
		hash,
		outcomes,
		time.Now().UTC().Format(time.RFC3339),
	); f != nil {
		return 0, f
	}

	return result, refused
}
