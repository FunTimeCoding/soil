package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/model/mark"
)

func (s *Store) RecentMarks(x context.Context, limit int) ([]mark.Mark, error) {
	var result []mark.Mark
	e := s.database.WithContext(x).
		Order("time DESC").
		Limit(limit).
		Find(&result).Error

	return result, e
}
