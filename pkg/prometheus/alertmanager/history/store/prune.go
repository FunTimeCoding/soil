package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
	"time"
)

func (s *Store) Prune(x context.Context, cutoff time.Time) (int, error) {
	r := s.database.WithContext(x).
		Where("started_at < ?", cutoff).
		Delete(record.Stub())

	return int(r.RowsAffected), r.Error
}
