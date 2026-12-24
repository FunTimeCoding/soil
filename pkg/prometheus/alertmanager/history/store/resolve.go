package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
	"time"
)

func (s *Store) Resolve(
	x context.Context,
	instance string,
	fingerprint string,
	at time.Time,
) error {
	return s.database.WithContext(x).
		Model(record.Stub()).
		Where(
			"instance = ? AND fingerprint = ? AND ended_at IS NULL",
			instance,
			fingerprint,
		).
		Update("ended_at", at).Error
}
