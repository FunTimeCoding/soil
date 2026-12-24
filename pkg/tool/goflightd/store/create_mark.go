package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/model/mark"
)

func (s *Store) CreateMark(x context.Context, v *mark.Mark) error {
	return s.database.WithContext(x).Create(v).Error
}
