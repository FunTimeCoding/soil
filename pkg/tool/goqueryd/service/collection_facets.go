package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/result"
)

func (s *Service) CollectionFacets(
	x context.Context,
	collection string,
	metadata map[string]string,
) ([]result.Facet, error) {
	return s.store.CollectionFacets(x, collection, metadata, 20)
}
