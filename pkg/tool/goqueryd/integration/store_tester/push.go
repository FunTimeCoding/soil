package store_tester

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/ollama"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/domain/content_hash"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store"
)

func Push(
	x context.Context,
	s *store.Store,
	o *ollama.Client,
	collection string,
	path string,
	body string,
	sourceType string,
) error {
	if e := s.EnsurePushCollection(x, collection); e != nil {
		return e
	}

	now := "2024-01-01T00:00:00Z"
	hash := content_hash.Sum(body)
	title := store.ExtractTitle(body, path)

	if e := s.InsertContent(x, hash, body, now); e != nil {
		return e
	}

	if e := s.InsertDocument(x, collection, path, title, hash, now); e != nil {
		return e
	}

	if e := insertEmbeddings(x, s, o, hash, path, body, now); e != nil {
		return e
	}

	if sourceType == "" {
		return nil
	}

	return s.SetSourceType(x, collection, path, sourceType)
}
