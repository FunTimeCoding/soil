package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/result"
)

func (s *Store) enrichMetadata(
	x context.Context,
	results []result.Search,
	identifiers []int,
) error {
	metadata, e := s.documentsMetadata(x, identifiers)

	if e != nil {
		return e
	}

	for i := range results {
		results[i].Metadata = metadata[identifiers[i]]

		if results[i].Metadata != nil {
			results[i].SourceType = FirstValue(
				results[i].Metadata[constant.SourceType],
			)
		}

		if results[i].SourceType != "" {
			continue
		}

		sourceType, f := s.ResolveSourceType(
			x,
			results[i].Collection,
			results[i].Path,
		)

		if f != nil {
			return f
		}

		results[i].SourceType = sourceType
	}

	return nil
}
