package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (s *Service) ScopeCounts(x context.Context) ([]memory_record.ScopeCount, error) {
	return s.store.ScopeCounts(x)
}
