package service

import "github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"

func (s *Service) SearchMemories(
	query string,
	limit int,
	memoryType string,
	tag string,
	scope string,
) ([]memory_record.SearchResult, error) {
	return s.store.SearchMemories(query, limit, memoryType, tag, scope)
}
