package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (s *Store) ListRelations(x context.Context) ([]memory_record.RelationOverview, error) {
	return s.relationOverviews(x, nil, "s.scope, s.name, t.scope, t.name")
}
