package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (s *Service) VisibleSearchResults(
	x context.Context,
	query string,
	limit int,
	memoryType string,
	tag string,
	scope string,
) ([]memory_record.SearchResult, error) {
	results, e := s.store.SearchMemories(
		x,
		query,
		limit,
		memoryType,
		tag,
		scope,
	)

	if e != nil {
		return nil, e
	}

	result := make([]memory_record.SearchResult, 0, len(results))

	for _, v := range results {
		if s.isHidden(v.Tags) {
			continue
		}

		result = append(result, v)
	}

	return result, nil
}
