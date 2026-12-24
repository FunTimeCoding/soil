package pause_store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/model/pause"
)

func (s *Store) Clear(x context.Context) error {
	return s.mapper.WithContext(x).Table(s.tableName).
		Where("1 = 1").
		Delete(pause.Stub()).Error
}
