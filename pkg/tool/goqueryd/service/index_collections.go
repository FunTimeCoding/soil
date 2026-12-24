package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/types/index_result"
)

func (s *Service) IndexCollections(x context.Context, collection string) ([]*index_result.IndexResult, error) {
	status, e := s.store.Status(x)

	if e != nil {
		return nil, e
	}

	var results []*index_result.IndexResult

	for _, c := range status.Collections {
		if c.Type == "push" {
			continue
		}

		if collection != "" && c.Name != collection {
			continue
		}

		r, f := s.store.Index(x, c.Name)

		if f != nil {
			return nil, f
		}

		results = append(
			results,
			index_result.New(
				c.Name,
				r.Indexed,
				r.Updated,
				r.Unchanged,
				r.Removed,
			),
		)
	}

	return results, nil
}
