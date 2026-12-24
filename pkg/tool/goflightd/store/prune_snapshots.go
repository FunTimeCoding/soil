package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/model/snapshot"
	"time"
)

func (s *Store) PruneSnapshots(x context.Context, cutoff time.Time) (int64, error) {
	result := s.database.WithContext(x).
		Where("time < ?", cutoff).
		Delete(snapshot.Stub())

	return result.RowsAffected, result.Error
}
