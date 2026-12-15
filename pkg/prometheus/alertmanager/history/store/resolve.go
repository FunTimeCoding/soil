package store

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
	"time"
)

func (s *Store) Resolve(
	instance string,
	fingerprint string,
	at time.Time,
) error {
	return s.database.
		Model(record.Stub()).
		Where(
			"instance = ? AND fingerprint = ? AND ended_at IS NULL",
			instance,
			fingerprint,
		).
		Update("ended_at", at).Error
}
