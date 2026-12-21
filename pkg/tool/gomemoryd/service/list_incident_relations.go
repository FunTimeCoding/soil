package service

import "github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"

func (s *Service) ListIncidentRelations(
	identifiers []int64,
) ([]memory_record.RelationOverview, error) {
	return s.store.ListIncidentRelations(identifiers)
}
