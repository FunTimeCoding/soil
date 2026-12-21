package store

import "github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"

func (s *Store) ListMemories(
	memoryType string,
	tag string,
	scope string,
	activeOnly bool,
) ([]memory_record.MemorySummary, error) {
	return s.queryMemories(memoryType, tag, scope, activeOnly, nil)
}
