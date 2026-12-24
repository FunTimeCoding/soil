package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/record"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/result"
)

func (s *Store) EnrichResults(
	x context.Context,
	results []result.Search,
	metadata map[string]string,
) ([]result.Search, error) {
	var keys []record.DocumentKey

	for _, r := range results {
		keys = append(
			keys,
			record.DocumentKey{Collection: r.Collection, Path: r.Path},
		)
	}

	identifierMap, e := s.documentIdentifiers(x, keys)

	if e != nil {
		return nil, e
	}

	var identifiers []int

	for _, k := range keys {
		identifiers = append(identifiers, identifierMap[k])
	}

	if f := s.enrichMetadata(x, results, identifiers); f != nil {
		return nil, f
	}

	var enriched []result.Search

	for _, r := range results {
		if !matchesMetadata(r.Metadata, r.SourceType, metadata) {
			continue
		}

		enriched = append(enriched, r)
	}

	return enriched, nil
}
