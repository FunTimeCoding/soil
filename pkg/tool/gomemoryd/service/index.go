package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (s *Service) index(x context.Context, m *memory_record.Memory) {
	s.report(s.syncIndex(x, m))
}
