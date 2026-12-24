package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
)

func (s *Store) UnresolvedCount(x context.Context) (int, error) {
	var result int64
	e := s.database.WithContext(x).
		Model(record.Stub()).
		Where("ended_at IS NULL").
		Count(&result).Error

	return int(result), e
}
