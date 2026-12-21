package service

import "github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"

func (s *Service) ScopeCounts() ([]memory_record.ScopeCount, error) {
	return s.store.ScopeCounts()
}
