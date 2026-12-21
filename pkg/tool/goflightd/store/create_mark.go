package store

import "github.com/funtimecoding/soil/pkg/tool/goflightd/model/mark"

func (s *Store) CreateMark(v *mark.Mark) error {
	return s.database.Create(v).Error
}
