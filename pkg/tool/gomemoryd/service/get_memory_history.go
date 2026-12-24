package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (s *Service) GetMemoryHistory(x context.Context, identifier int64) ([]memory_record.Version, error) {
	return s.store.GetMemoryHistory(x, identifier)
}
