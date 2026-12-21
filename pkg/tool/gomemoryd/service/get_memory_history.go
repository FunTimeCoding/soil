package service

import "github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"

func (s *Service) GetMemoryHistory(identifier int64) ([]memory_record.Version, error) {
	return s.store.GetMemoryHistory(identifier)
}
