package store

import "github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"

func (s *Store) ListChildren(parentIdentifier int64) ([]memory_record.MemorySummary, error) {
	return s.listChildMemories(parentIdentifier)
}
