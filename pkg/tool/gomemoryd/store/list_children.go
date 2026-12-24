package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (s *Store) ListChildren(x context.Context, parentIdentifier int64) ([]memory_record.MemorySummary, error) {
	return s.listChildMemories(x, parentIdentifier)
}
