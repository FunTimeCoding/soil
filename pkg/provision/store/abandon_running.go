package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/constant"
)

func (s *Store) AbandonRunning(x context.Context) error {
	return s.mapper.
		WithContext(x).
		Table(s.tableName).
		Where("status = ?", constant.StoreStatusRunning).
		Updates(
			map[string]any{
				"status":       constant.StoreStatusError,
				"error_output": constant.StoreAbandoned,
			},
		).Error
}
