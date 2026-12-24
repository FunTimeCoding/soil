package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (s *Service) SearchMemories(
	x context.Context,
	query string,
	limit int,
	memoryType string,
	tag string,
	scope string,
) ([]memory_record.SearchResult, error) {
	return s.store.SearchMemories(x, query, limit, memoryType, tag, scope)
}
