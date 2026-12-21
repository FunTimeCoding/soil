package store

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/provision/model/run"
)

func (s *Store) Create(r *run.Run) {
	errors.Panic(s.mapper.Table(s.tableName).Create(r).Error)
}
