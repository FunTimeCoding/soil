package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/model/event"
	"time"
)

func (s *Store) PruneEvents(x context.Context, cutoff time.Time) (int64, error) {
	result := s.database.WithContext(x).Where("time < ?", cutoff).Delete(
		event.Stub(),
	)

	return result.RowsAffected, result.Error
}
