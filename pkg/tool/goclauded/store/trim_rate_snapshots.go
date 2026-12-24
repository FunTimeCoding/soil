package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/rate_snapshot"
)

func (s *Store) TrimRateSnapshots(x context.Context) error {
	return s.database.WithContext(x).Where(
		"create_time < ?",
		s.clock().AddDate(0, 0, -7),
	).Delete(
		rate_snapshot.Stub(),
	).Error
}
