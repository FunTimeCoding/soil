package pause_store

import "github.com/funtimecoding/soil/pkg/provision/model/pause"

func (s *Store) Clear() error {
	return s.mapper.Table(s.tableName).
		Where("1 = 1").
		Delete(pause.Stub()).Error
}
