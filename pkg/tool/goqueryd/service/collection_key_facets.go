package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/result"
	"math"
)

func (s *Service) CollectionKeyFacets(
	x context.Context,
	collection string,
	key string,
) ([]result.Facet, error) {
	return s.store.CollectionFacets(x, collection, nil, math.MaxInt, key)
}
