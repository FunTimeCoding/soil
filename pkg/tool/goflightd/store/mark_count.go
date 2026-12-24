package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/model/mark"
)

func (s *Store) MarkCount(x context.Context) (int64, error) {
	var result int64
	e := s.database.WithContext(x).Model(mark.Stub()).Count(&result).Error

	return result, e
}
