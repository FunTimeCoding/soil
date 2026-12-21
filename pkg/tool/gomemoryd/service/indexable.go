package service

import "github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"

func (s *Service) indexable(m *memory_record.Memory) bool {
	return m.IsActive && !s.isHidden(m.Tags)
}
