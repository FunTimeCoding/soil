package store

import "github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"

func (s *Store) UnresolvedFingerprints(instance string) ([]string, error) {
	var result []string

	return result, s.database.
		Model(record.Stub()).
		Where("instance = ? AND ended_at IS NULL", instance).
		Order("fingerprint").
		Pluck("fingerprint", &result).Error
}
