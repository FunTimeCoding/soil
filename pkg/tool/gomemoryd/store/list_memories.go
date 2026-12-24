package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (s *Store) ListMemories(
	x context.Context,
	memoryType string,
	tag string,
	scope string,
	activeOnly bool,
) ([]memory_record.MemorySummary, error) {
	return s.queryMemories(x, memoryType, tag, scope, activeOnly, nil)
}
