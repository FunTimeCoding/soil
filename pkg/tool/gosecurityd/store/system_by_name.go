package store

import (
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/store/system"
)

func (s *Store) SystemByName(name string) (*system.System, error) {
	var result system.System

	if e := relational.FetchOne(
		s.database.Where(map[string]any{"name": name}),
		&result,
		constant.SystemKind,
		name,
	); e != nil {
		return nil, e
	}

	return &result, nil
}
