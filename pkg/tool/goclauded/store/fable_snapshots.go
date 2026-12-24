package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/fable_snapshot"
	"time"
)

func (s *Store) FableSnapshots(x context.Context, since time.Time) ([]fable_snapshot.Snapshot, error) {
	var result []fable_snapshot.Snapshot

	return result, s.database.WithContext(x).Where("create_time > ?", since).Order(
		"create_time ASC",
	).Find(
		&result,
	).Error
}
