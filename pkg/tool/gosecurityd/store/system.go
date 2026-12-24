package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/system"
)

func (s *Store) System(x context.Context, name string) (*system.System, error) {
	var result system.System

	if e := relational.FetchOne(
		s.database.WithContext(x).Where(map[string]any{"name": name}),
		&result,
		constant.SystemKind,
		name,
	); e != nil {
		return nil, e
	}

	return &result, nil
}
