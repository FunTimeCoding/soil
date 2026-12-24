package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
)

func (s *Store) Count(x context.Context) (int, error) {
	var result int64
	e := s.database.WithContext(x).Model(record.Stub()).Count(&result).Error

	return int(result), e
}
