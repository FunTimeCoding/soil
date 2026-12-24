package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (s *Service) GetMemory(x context.Context, identifier int64) (*memory_record.Memory, error) {
	return s.store.GetMemory(x, identifier)
}
