package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (s *Service) ListRelations(x context.Context) ([]memory_record.RelationOverview, error) {
	return s.store.ListRelations(x)
}
