package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/model/event"
)

func (s *Store) EventCount(x context.Context) (int64, error) {
	var result int64
	e := s.database.WithContext(x).Model(event.Stub()).Count(&result).Error

	return result, e
}
