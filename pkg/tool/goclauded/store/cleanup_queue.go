package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/queue"
	"time"
)

func (s *Store) CleanupQueue(x context.Context, cutoff time.Time) (int64, error) {
	result := s.database.WithContext(x).Where(
		"consume_time IS NOT NULL AND create_time < ?",
		cutoff,
	).Delete(
		queue.Stub(),
	)

	return result.RowsAffected, result.Error
}
