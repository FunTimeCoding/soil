package store

import "github.com/funtimecoding/soil/pkg/tool/gomemoryd/store/record"

func (s *Store) ListRelations() ([]record.RelationOverview, error) {
	return s.relationOverviews(nil, "s.scope, s.name, t.scope, t.name")
}
