package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/raid/model/raid"
)

func (s *Store) updateReport(
	x context.Context,
	identifier uint,
	columns map[string]any,
) error {
	return s.mapper.WithContext(x).Model(raid.Stub()).
		Where("id = ?", identifier).
		Updates(columns).Error
}
