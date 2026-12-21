package service

import "github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"

func (s *Service) ListRelated(identifier int64) ([]memory_record.Related, error) {
	return s.store.ListRelated(identifier)
}
