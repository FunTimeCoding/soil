package service

import "github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"

func (s *Service) ListMemories(
	memoryType string,
	tag string,
	scope string,
	activeOnly bool,
) ([]memory_record.MemorySummary, error) {
	return s.store.ListMemories(memoryType, tag, scope, activeOnly)
}
