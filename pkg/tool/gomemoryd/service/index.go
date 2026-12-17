package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/store/record"
)

func (s *Service) index(x context.Context, m *record.Memory) {
	s.report(s.syncIndex(x, m))
}
