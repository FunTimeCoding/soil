package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (s *Service) ListIncidentRelations(
	x context.Context,
	identifiers []int64,
) ([]memory_record.RelationOverview, error) {
	return s.store.ListIncidentRelations(x, identifiers)
}
