package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (s *Store) ListRootMemories(
	x context.Context,
	memoryType string,
	tag string,
	scope string,
	activeOnly bool,
) ([]memory_record.MemorySummary, error) {
	roots := true

	return s.queryMemories(x, memoryType, tag, scope, activeOnly, &roots)
}
