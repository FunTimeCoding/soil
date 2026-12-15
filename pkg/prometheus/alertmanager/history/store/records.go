package store

import "github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"

func (s *Store) Records(name string) ([]record.Record, error) {
	var result []record.Record

	return result, s.database.
		Where("name = ?", name).
		Order("started_at DESC").
		Find(&result).Error
}
