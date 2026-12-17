package service

import "github.com/funtimecoding/soil/pkg/tool/gomemoryd/store/record"

func (s *Service) ListIncidentRelations(
	identifiers []int64,
) ([]record.RelationOverview, error) {
	return s.store.ListIncidentRelations(identifiers)
}
