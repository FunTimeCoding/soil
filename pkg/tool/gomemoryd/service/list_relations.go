package service

import "github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"

func (s *Service) ListRelations() ([]memory_record.RelationOverview, error) {
	return s.store.ListRelations()
}
