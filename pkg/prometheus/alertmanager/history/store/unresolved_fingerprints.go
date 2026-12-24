package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
)

func (s *Store) UnresolvedFingerprints(x context.Context, instance string) ([]string, error) {
	var result []string

	return result, s.database.WithContext(x).
		Model(record.Stub()).
		Where("instance = ? AND ended_at IS NULL", instance).
		Order("fingerprint").
		Pluck("fingerprint", &result).Error
}
