package service

import "github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"

func (s *Service) GetMemory(identifier int64) (*memory_record.Memory, error) {
	return s.store.GetMemory(identifier)
}
