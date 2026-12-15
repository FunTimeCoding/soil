package store

import "github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"

func (s *Store) Newer(
	identifier uint,
	limit int,
) ([]record.Record, error) {
	var result []record.Record

	return result, s.database.
		Where("identifier > ?", identifier).
		Order("identifier").
		Limit(limit).
		Find(&result).Error
}
