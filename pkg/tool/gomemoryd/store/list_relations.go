package store

import "github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"

func (s *Store) ListRelations() ([]memory_record.RelationOverview, error) {
	return s.relationOverviews(nil, "s.scope, s.name, t.scope, t.name")
}
