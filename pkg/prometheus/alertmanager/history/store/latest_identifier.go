package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
)

func (s *Store) LatestIdentifier(x context.Context) (uint, error) {
	var result uint

	return result, s.database.WithContext(x).
		Model(record.Stub()).
		Select("COALESCE(MAX(identifier), 0)").
		Scan(&result).Error
}
