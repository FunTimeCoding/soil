package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (s *Service) syncIndex(
	x context.Context,
	m *memory_record.Memory,
) error {
	p := s.projection(ScopeCollection(m.Scope))

	if !s.indexable(m) {
		return p.Delete(x, memoryPath(m.Identifier))
	}

	return p.Push(x, memoryDocument(m))
}
