package service

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/domain/content_hash"
	"time"
)

func (s *Service) PushDocument(
	x context.Context,
	collection string,
	path string,
	body string,
	metadata map[string][]string,
) (string, error) {
	if e := s.store.EnsurePushCollection(x, collection); e != nil {
		return "", classifyWrite(e)
	}

	now := time.Now().UTC().Format(time.RFC3339)
	hash := content_hash.Sum(body)
	fresh, e := s.store.PushDocument(x, collection, path, body, metadata, now)

	if e != nil {
		return "", classifyWrite(e)
	}

	if !fresh {
		return "", nil
	}

	_, f := s.embedDocument(x, hash, path, body)

	switch {
	case f == nil:
		return "", nil
	case validation.Is(f):
		return fmt.Sprintf(constant.EmbeddingRefused, f), nil
	default:
		return fmt.Sprintf(constant.EmbeddingPending, f), nil
	}
}
