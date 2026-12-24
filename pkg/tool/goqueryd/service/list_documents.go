package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/result"
)

func (s *Service) ListDocuments(
	x context.Context,
	collection string,
	metadata map[string]string,
	limit int,
	offset int,
	full bool,
) (*result.ListOutcome, error) {
	results, e := s.store.ListDocuments(
		x,
		collection,
		metadata,
		limit,
		offset,
		full,
	)

	if e != nil {
		return nil, e
	}

	facets, f := s.store.CollectionFacets(x, collection, metadata, 20)

	if f != nil {
		return nil, f
	}

	return result.NewListOutcome(results, facets), nil
}
