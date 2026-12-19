package store

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/rate_snapshot"
	"time"
)

func (s *Store) RateSnapshots(since time.Time) ([]rate_snapshot.Snapshot, error) {
	var result []rate_snapshot.Snapshot

	return result, s.database.Where("create_time > ?", since).Order(
		"create_time ASC",
	).Find(
		&result,
	).Error
}
