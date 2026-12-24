package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/model/run"
)

func (s *Store) Create(
	x context.Context,
	r *run.Run,
) error {
	return s.mapper.WithContext(x).Table(s.tableName).Create(r).Error
}
