package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/fable_snapshot"
)

func (s *Store) TrimFableSnapshots(x context.Context) error {
	return s.database.WithContext(x).Where(
		"create_time < ?",
		s.clock().AddDate(0, 0, -7),
	).Delete(
		fable_snapshot.Stub(),
	).Error
}
